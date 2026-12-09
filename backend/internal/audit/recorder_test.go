package audit

import (
	"net/http/httptest"
	"strings"
	"testing"

	"hrbust-nekohub/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestMaskEmail(t *testing.T) {
	cases := map[string]string{
		"alice@stu.hrbust.edu.cn": "a***@stu.hrbust.edu.cn",
		"a@b.com":                 "a***@b.com",
		"plain":                   "p***",
	}
	for in, want := range cases {
		if got := MaskEmail(in); got != want {
			t.Fatalf("MaskEmail(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRecorderWritesBestEffort(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.AuditLog{}); err != nil {
		t.Fatal(err)
	}
	rec := New(db, nil)

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/test", nil)
	c.Request.RemoteAddr = "203.0.113.9:1234"
	c.Request.Header.Set("User-Agent", "audit-test")
	c.Set("requestID", "req-12345678")
	c.Set("currentUser", &model.User{ID: 7, Nickname: "tester", Role: "user"})
	SetDetail(c, map[string]any{"note": "hello"})

	rec.Record(c, Event{
		Category:    "user",
		Action:      "user.test",
		Result:      "success",
		TargetType:  "material",
		TargetID:    42,
		TargetLabel: "test material",
	})

	var rows []model.AuditLog
	if err := db.Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
	row := rows[0]
	if row.ActorID == nil || *row.ActorID != 7 || row.ActorName != "tester" {
		t.Fatalf("actor not recorded: %+v", row)
	}
	if row.IP != "203.0.113.9" || row.RequestID != "req-12345678" {
		t.Fatalf("request metadata not recorded: %+v", row)
	}
	if !strings.Contains(row.Detail, "hello") {
		t.Fatalf("detail = %q", row.Detail)
	}
}

func TestNilRecorderIsSafe(t *testing.T) {
	var rec *Recorder
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/test", nil)
	rec.Record(c, Event{Action: "noop"})
	SetDetail(nil, nil)
	SetReason(nil, "")
}
