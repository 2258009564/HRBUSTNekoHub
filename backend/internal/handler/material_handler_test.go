package handler

import (
	"bytes"
	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestDownloadLimiterPairCooldownAndWindow(t *testing.T) {
	now := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	limiter := newDownloadLimiter(func() time.Time { return now })

	if ok, msg := limiter.allow(10, 1); !ok || msg != "" {
		t.Fatalf("first download should pass, got ok=%v msg=%q", ok, msg)
	}
	if ok, _ := limiter.allow(10, 1); ok {
		t.Fatal("immediate repeat on same material should be rate limited")
	}

	now = now.Add(downloadPairCooldown)
	if ok, msg := limiter.allow(10, 1); !ok {
		t.Fatalf("download after cooldown should pass, got %q", msg)
	}

	// Hit per-user burst limit across distinct materials (2 prior calls + 13 loop calls = 15 total).
	for i := uint64(2); i < downloadUserLimit; i++ {
		if ok, msg := limiter.allow(10, i); !ok {
			t.Fatalf("download #%d should pass before limit, got %q", i, msg)
		}
	}
	if ok, _ := limiter.allow(10, 999); ok {
		t.Fatal("exceeding per-user minute limit should be blocked")
	}

	// Another user remains unaffected.
	if ok, msg := limiter.allow(11, 1); !ok {
		t.Fatalf("other user should not be blocked, got %q", msg)
	}

	// Sliding window expires after 1 minute.
	now = now.Add(downloadUserWindow + time.Second)
	if ok, msg := limiter.allow(10, 999); !ok {
		t.Fatalf("user limit should reset after 1 minute window, got %q", msg)
	}
}

func TestEscapeLike(t *testing.T) {
	if got := escapeLike(`100%_test\path`); got != `100\%\_test\\path` {
		t.Fatalf("escapeLike = %q", got)
	}
	if got := escapeLike("高等数学"); got != "高等数学" {
		t.Fatalf("escapeLike = %q", got)
	}
}

func TestMaterialHandlerValidation(t *testing.T) {
	cfg := &config.Config{MaxUploadSizeBytes: 10 * 1024 * 1024}
	h := NewMaterialHandler(nil, cfg, nil)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, &model.User{ID: 1, Role: model.RoleUser, IsVerified: true})
		c.Next()
	})
	r.GET("/materials/:id", h.Get)
	r.POST("/materials/presign-upload", h.PresignUpload)
	r.POST("/materials/:id/confirm", h.ConfirmUpload)
	r.POST("/materials/:id/download", h.Download)
	r.DELETE("/materials/:id", h.DeleteMine)
	r.POST("/materials/:id/report", h.Report)
	r.POST("/materials/check-duplicate", h.CheckDuplicate)
	r.POST("/materials/:id/preview", h.Preview)
	r.POST("/materials/:id/like", h.ToggleLike)
	r.POST("/materials/:id/favorite", h.ToggleFavorite)
	r.POST("/materials/:id/share", h.Share)

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"get invalid id", http.MethodGet, "/materials/abc", ""},
		{"confirm invalid id", http.MethodPost, "/materials/abc/confirm", ""},
		{"download invalid id", http.MethodPost, "/materials/abc/download", ""},
		{"delete invalid id", http.MethodDelete, "/materials/abc", ""},
		{"report invalid id", http.MethodPost, "/materials/abc/report", `{"reason_type":"spam"}`},
		{"report invalid reason", http.MethodPost, "/materials/1/report", `{"reason_type":"invalid_reason"}`},
		{"presign whitespace course_name", http.MethodPost, "/materials/presign-upload", `{"major_id":1,"course_name":"   ","grade":1,"file_name":"note.pdf","file_size":1024}`},
		{"presign invalid grade", http.MethodPost, "/materials/presign-upload", `{"major_id":1,"course_name":"高数","grade":9,"file_name":"note.pdf","file_size":1024}`},
		{"presign invalid share_scope", http.MethodPost, "/materials/presign-upload", `{"major_id":1,"course_name":"高数","grade":1,"share_scope":"planet","file_name":"note.pdf","file_size":1024}`},
		{"presign zero size", http.MethodPost, "/materials/presign-upload", `{"major_id":1,"course_name":"高数","grade":1,"file_name":"note.pdf","file_size":0}`},
		{"presign oversize", http.MethodPost, "/materials/presign-upload", `{"major_id":1,"course_name":"高数","grade":1,"file_name":"note.pdf","file_size":999999999}`},
		{"presign unsupported ext", http.MethodPost, "/materials/presign-upload", `{"major_id":1,"course_name":"高数","grade":1,"file_name":"malware.exe","file_size":1024}`},
		{"presign invalid hash", http.MethodPost, "/materials/presign-upload", `{"major_id":1,"course_name":"高数","grade":1,"file_name":"note.pdf","file_size":1024,"file_hash":"badhash"}`},
		{"check-duplicate invalid hash", http.MethodPost, "/materials/check-duplicate", `{"file_hash":"not-sha256"}`},
		{"preview invalid id", http.MethodPost, "/materials/abc/preview", ""},
		{"like invalid id", http.MethodPost, "/materials/abc/like", ""},
		{"favorite invalid id", http.MethodPost, "/materials/abc/favorite", ""},
		{"share invalid id", http.MethodPost, "/materials/abc/share", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var bodyReader *bytes.Buffer
			if tc.body != "" {
				bodyReader = bytes.NewBufferString(tc.body)
			} else {
				bodyReader = &bytes.Buffer{}
			}
			req := httptest.NewRequest(tc.method, tc.path, bodyReader)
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

func TestNormalizeTagsAndSHA256(t *testing.T) {
	tags := normalizeTags([]string{" 历年真题 ", "历年真题", "a,b", "实验报告", "课件PPT", "思维导图", "学长笔记", "额外标签"})
	if len(tags) != 5 {
		t.Fatalf("expected max 5 deduplicated tags, got %v", tags)
	}
	if !isValidSHA256(strings.Repeat("a", 64)) {
		t.Fatal("expected valid 64-char hex sha256")
	}
	if isValidSHA256("xyz") {
		t.Fatal("expected invalid sha256")
	}
}
