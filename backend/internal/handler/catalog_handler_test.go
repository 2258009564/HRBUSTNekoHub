package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCatalogHandlerValidation(t *testing.T) {
	h := NewCatalogHandler(nil)
	r := gin.New()
	r.POST("/majors", h.CreateMajor)
	r.POST("/courses", h.CreateCourse)

	cases := []struct {
		name string
		path string
		body string
	}{
		{"create major whitespace college", "/majors", `{"college":"   ","name":"软件工程"}`},
		{"create major short name", "/majors", `{"college":"计算机学院","name":"A"}`},
		{"create course short name", "/courses", `{"name":"A","grade":1}`},
		{"create course invalid grade", "/courses", `{"name":"高等数学","grade":5}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body=%s)", w.Code, w.Body.String())
			}
		})
	}
}
