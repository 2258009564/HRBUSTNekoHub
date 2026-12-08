package handler

import (
	"bytes"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/verification"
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
	h := NewAdminHandler(nil, nil, nil)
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

func TestAdminSetUserVerifiedUnifiedChain(t *testing.T) {
	db := setupHandlerTestDB(t)
	svc := verification.NewService(db, "admin-test-salt", nil)
	h := NewAdminHandler(db, nil, svc)

	u1 := model.User{Email: "s1@qq.com", PasswordHash: "x", Nickname: "学生1", Role: model.RoleUser}
	u2 := model.User{Email: "s2@qq.com", PasswordHash: "x", Nickname: "学生2", Role: model.RoleUser}
	adminUser := model.User{Email: "adm@qq.com", PasswordHash: "x", Nickname: "副管", Role: model.RoleAdmin}
	for _, u := range []*model.User{&u1, &u2, &adminUser} {
		if err := db.Create(u).Error; err != nil {
			t.Fatalf("create user failed: %v", err)
		}
	}

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, &model.User{ID: 999, Role: model.RoleAdmin})
		c.Next()
	})
	r.PATCH("/users/:id/verify", h.SetUserVerified)

	doPatch := func(path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPatch, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	// Regular user without student_id and without exempt must return 400.
	if w := doPatch("/users/1/verify", `{"is_verified":true}`); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when student_id missing, got %d (%s)", w.Code, w.Body.String())
	}

	// Manual verify with student_id binds hash and method="manual".
	if w := doPatch("/users/1/verify", `{"is_verified":true,"student_id":"2023010101"}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on manual student verify, got %d (%s)", w.Code, w.Body.String())
	}

	// Duplicate student_id on u2 returns 409.
	if w := doPatch("/users/2/verify", `{"is_verified":true,"student_id":"2023010101"}`); w.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate student_id, got %d (%s)", w.Code, w.Body.String())
	}

	// Ban u1 -> revoking verification must return 409 and keep student_id_hash locked.
	db.Model(&model.User{}).Where("id = ?", u1.ID).Update("is_banned", true)
	if w := doPatch("/users/1/verify", `{"is_verified":false}`); w.Code != http.StatusConflict {
		t.Fatalf("expected 409 revoking banned user, got %d (%s)", w.Code, w.Body.String())
	}

	// Exempt verify on u2 succeeds without student ID, and admin user can verify without student_id.
	if w := doPatch("/users/2/verify", `{"is_verified":true,"exempt":true}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on exempt verify, got %d (%s)", w.Code, w.Body.String())
	}
	if w := doPatch("/users/3/verify", `{"is_verified":true}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on admin verify without student_id, got %d (%s)", w.Code, w.Body.String())
	}
}
