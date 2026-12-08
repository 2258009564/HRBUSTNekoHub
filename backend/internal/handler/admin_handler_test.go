package handler

import (
	"bytes"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestParseListParams(t *testing.T) {
	allowed := map[string]string{
		"created_at": "materials.created_at",
		"title":      "materials.title",
	}

	t.Run("defaults and clamping", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/?page=-2&page_size=999", nil)

		p := parseListParams(c, allowed, "created_at")
		if p.Page != 1 || p.PageSize != 20 || p.Sort != "materials.created_at" || p.Order != "DESC" || p.HasSort {
			t.Fatalf("unexpected params: %+v", p)
		}
	})

	t.Run("whitelisted sort and asc order", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/?page=3&page_size=50&sort=title&order=asc", nil)

		p := parseListParams(c, allowed, "created_at")
		if p.Page != 3 || p.PageSize != 50 || p.Sort != "materials.title" || p.Order != "ASC" || !p.HasSort {
			t.Fatalf("unexpected params: %+v", p)
		}
	})

	t.Run("sql injection sort key falls back to default", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/?sort=1;DROP+TABLE+users--&order=invalid", nil)

		p := parseListParams(c, allowed, "created_at")
		if p.Sort != "materials.created_at" || p.Order != "DESC" || p.HasSort {
			t.Fatalf("unexpected params: %+v", p)
		}
	})
}

func TestAdminHandlerValidation(t *testing.T) {
	h := NewAdminHandler(nil, nil)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, &model.User{ID: 1, Role: model.RoleAdmin})
		c.Next()
	})
	r.DELETE("/materials/:id", h.DeleteMaterial)
	r.POST("/reports/:id/resolve", h.ResolveReport)
	r.PATCH("/users/:id/verify", h.SetUserVerified)
	r.PATCH("/users/:id/ban", h.SetUserBanned)
	r.PATCH("/buckets/:id", h.UpdateBucket)
	r.POST("/materials/batch-delete", h.BatchDeleteMaterials)
	r.POST("/reports/batch-resolve", h.BatchResolveReports)

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"delete material invalid id", http.MethodDelete, "/materials/abc", ""},
		{"resolve report invalid id", http.MethodPost, "/reports/abc/resolve", `{"action":"dismiss"}`},
		{"resolve report missing action", http.MethodPost, "/reports/1/resolve", `{}`},
		{"verify user invalid id", http.MethodPatch, "/users/abc/verify", `{"is_verified":true}`},
		{"ban user self-ban blocked", http.MethodPatch, "/users/1/ban", `{"is_banned":true}`},
		{"update bucket empty fields", http.MethodPatch, "/buckets/r2-1", `{}`},
		{"batch delete empty ids", http.MethodPost, "/materials/batch-delete", `{"ids":[]}`},
		{"batch resolve invalid action", http.MethodPost, "/reports/batch-resolve", `{"ids":[1],"action":"nuke"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body=%s)", w.Code, w.Body.String())
			}
		})
	}
}
