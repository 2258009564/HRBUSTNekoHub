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
	r.POST("/courses/link-majors", h.LinkCourseMajors)
	r.DELETE("/courses/:id/majors/:majorId", h.UnlinkCourseMajor)

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"create major whitespace college", http.MethodPost, "/majors", `{"college":"   ","name":"软件工程"}`},
		{"create major short name", http.MethodPost, "/majors", `{"college":"计算机学院","name":"A"}`},
		{"create course short name", http.MethodPost, "/courses", `{"name":"A","grade":1}`},
		{"create course invalid grade", http.MethodPost, "/courses", `{"name":"高等数学","grade":5}`},
		{"create course invalid share_scope", http.MethodPost, "/courses", `{"name":"高等数学","grade":1,"share_scope":"universe"}`},
		{"link courses missing target", http.MethodPost, "/courses/link-majors", `{"shared_major_ids":[1]}`},
		{"link courses invalid share_scope", http.MethodPost, "/courses/link-majors", `{"course_name":"高数","share_scope":"bad"}`},
		{"link courses empty majors when shared", http.MethodPost, "/courses/link-majors", `{"course_name":"高数","share_scope":"shared","shared_major_ids":[]}`},
		{"unlink invalid course id", http.MethodDelete, "/courses/abc/majors/1", ""},
		{"unlink invalid major id", http.MethodDelete, "/courses/1/majors/abc", ""},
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
