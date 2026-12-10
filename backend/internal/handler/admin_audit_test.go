package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"hrbust-nekohub/internal/geoip"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestListAuditLogsFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.AuditLog{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	rows := []model.AuditLog{
		{Category: "auth", Action: "auth.login_failed", Result: "failure", TargetLabel: "a***@x.com", CreatedAt: now},
		{Category: "admin", Action: "admin.material.delete", Result: "success", TargetLabel: "高数", CreatedAt: now},
		{Category: "admin", Action: "admin.user.ban", Result: "success", TargetLabel: "tester", CreatedAt: now.Add(-48 * time.Hour)},
	}
	for i := range rows {
		if err := db.Create(&rows[i]).Error; err != nil {
			t.Fatal(err)
		}
	}

	h := NewAdminHandler(db, nil, nil)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, &model.User{ID: 1, Role: model.RoleAdmin})
		c.Next()
	})
	r.GET("/api/admin/audit-logs", h.ListAuditLogs)

	req := httptest.NewRequest(http.MethodGet, "/api/admin/audit-logs?category=admin&page_size=10", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Items []model.AuditLog `json:"items"`
		Total int64            `json:"total"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Total != 2 || len(resp.Items) != 2 {
		t.Fatalf("admin filter returned total=%d items=%d, want 2", resp.Total, len(resp.Items))
	}

	from := now.Add(-24 * time.Hour).Format("2006-01-02")
	req = httptest.NewRequest(http.MethodGet, "/api/admin/audit-logs?from="+from+"&page_size=10", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("date filter status = %d: %s", w.Code, w.Body.String())
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Total != 2 {
		t.Fatalf("date filter total = %d, want 2", resp.Total)
	}
}

func TestListAuditLogsAttachesIPLocation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.AuditLog{}); err != nil {
		t.Fatal(err)
	}
	row := model.AuditLog{Category: "auth", Action: "auth.login", Result: "success", IP: "203.0.113.9", CreatedAt: time.Now()}
	if err := db.Create(&row).Error; err != nil {
		t.Fatal(err)
	}

	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"country":"中国","region":"黑龙江省","city":"哈尔滨市"}`))
	}))
	defer provider.Close()

	h := NewAdminHandler(db, nil, nil).WithIPGeo(geoip.New(provider.URL+"/{ip}", time.Second, time.Hour))
	r := gin.New()
	r.GET("/api/admin/audit-logs", h.ListAuditLogs)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/admin/audit-logs", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Items []struct {
			IP         string `json:"ip"`
			IPLocation string `json:"ip_location"`
		} `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(resp.Items))
	}
	if resp.Items[0].IP != "203.0.113.9" {
		t.Fatalf("ip = %q", resp.Items[0].IP)
	}
	if want := "中国 黑龙江省 哈尔滨市"; resp.Items[0].IPLocation != want {
		t.Fatalf("ip_location = %q, want %q", resp.Items[0].IPLocation, want)
	}
}
