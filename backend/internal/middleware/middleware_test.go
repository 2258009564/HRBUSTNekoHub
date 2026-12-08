package middleware

import (
	"hrbust-nekohub/internal/model"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestCORS(t *testing.T) {
	t.Run("allowed origin sets headers and vary", func(t *testing.T) {
		r := gin.New()
		r.Use(CORS([]string{"https://nekohub.example.com/"}))
		r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set("Origin", "https://nekohub.example.com")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", w.Code)
		}
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "https://nekohub.example.com" {
			t.Fatalf("Access-Control-Allow-Origin = %q", got)
		}
		if got := w.Header().Get("Vary"); got != "Origin" {
			t.Fatalf("Vary = %q, want Origin", got)
		}
	})

	t.Run("disallowed origin does not set allow-origin", func(t *testing.T) {
		r := gin.New()
		r.Use(CORS([]string{"https://nekohub.example.com"}))
		r.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set("Origin", "https://evil.example.com")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("unexpected Access-Control-Allow-Origin = %q", got)
		}
	})

	t.Run("wildcard allows any origin", func(t *testing.T) {
		r := gin.New()
		r.Use(CORS([]string{"*"}))
		r.OPTIONS("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

		req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
		req.Header.Set("Origin", "https://any.example.com")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusNoContent {
			t.Fatalf("OPTIONS status = %d, want 204", w.Code)
		}
		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want *", got)
		}
	})
}

func TestAuthRequiredHeaderValidation(t *testing.T) {
	r := gin.New()
	r.Use(AuthRequired(nil, "secret"))
	r.GET("/me", func(c *gin.Context) { c.Status(http.StatusOK) })

	for _, tc := range []struct {
		name   string
		header string
	}{
		{"missing header", ""},
		{"non-bearer prefix", "Basic abc"},
		{"invalid jwt", "Bearer not.a.valid.jwt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/me", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", w.Code)
			}
		})
	}
}

func TestVerifiedAndNotBanned(t *testing.T) {
	cases := []struct {
		name     string
		user     *model.User
		wantCode int
	}{
		{"no user", nil, http.StatusUnauthorized},
		{"banned user", &model.User{ID: 1, IsVerified: true, IsBanned: true}, http.StatusForbidden},
		{"unverified user", &model.User{ID: 2, IsVerified: false, IsBanned: false}, http.StatusForbidden},
		{"verified active user", &model.User{ID: 3, IsVerified: true, IsBanned: false}, http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.Use(func(c *gin.Context) {
				if tc.user != nil {
					c.Set(ContextUserKey, tc.user)
				}
				c.Next()
			})
			r.Use(VerifiedAndNotBanned())
			r.POST("/upload", func(c *gin.Context) { c.Status(http.StatusOK) })

			req := httptest.NewRequest(http.MethodPost, "/upload", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d (body=%s)", w.Code, tc.wantCode, w.Body.String())
			}
		})
	}
}

func TestAdminRequired(t *testing.T) {
	cases := []struct {
		name     string
		user     *model.User
		wantCode int
	}{
		{"no user", nil, http.StatusForbidden},
		{"regular user", &model.User{ID: 1, Role: model.RoleUser}, http.StatusForbidden},
		{"admin user", &model.User{ID: 2, Role: model.RoleAdmin}, http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.Use(func(c *gin.Context) {
				if tc.user != nil {
					c.Set(ContextUserKey, tc.user)
				}
				c.Next()
			})
			r.Use(AdminRequired())
			r.GET("/admin", func(c *gin.Context) { c.Status(http.StatusOK) })

			req := httptest.NewRequest(http.MethodGet, "/admin", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d", w.Code, tc.wantCode)
			}
		})
	}
}

func TestNotBanned(t *testing.T) {
	cases := []struct {
		name     string
		user     *model.User
		wantCode int
	}{
		{"no user", nil, http.StatusUnauthorized},
		{"banned user", &model.User{ID: 1, IsBanned: true}, http.StatusForbidden},
		{"active unverified user", &model.User{ID: 2, IsVerified: false, IsBanned: false}, http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.Use(func(c *gin.Context) {
				if tc.user != nil {
					c.Set(ContextUserKey, tc.user)
				}
				c.Next()
			})
			r.Use(NotBanned())
			r.POST("/comment", func(c *gin.Context) { c.Status(http.StatusOK) })

			req := httptest.NewRequest(http.MethodPost, "/comment", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d", w.Code, tc.wantCode)
			}
		})
	}
}

func TestOptionalAuthGuestPassThrough(t *testing.T) {
	r := gin.New()
	r.Use(OptionalAuth(nil, "secret"))
	r.GET("/materials", func(c *gin.Context) {
		if CurrentUser(c) != nil {
			t.Fatal("expected nil user for guest")
		}
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/materials", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
}
