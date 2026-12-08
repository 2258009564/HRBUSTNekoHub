package handler

import (
	"bytes"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestValidateCommentContent(t *testing.T) {
	if got, msg := validateCommentContent("  很有用的真题！ "); msg != "" || got != "很有用的真题！" {
		t.Fatalf("unexpected result: got=%q msg=%q", got, msg)
	}
	if _, msg := validateCommentContent("   "); msg == "" {
		t.Fatal("expected error for empty/whitespace comment")
	}
	long := strings.Repeat("猫", 1001)
	if _, msg := validateCommentContent(long); msg == "" {
		t.Fatal("expected error for >1000 rune comment")
	}
}

func TestToCommentDTOIncludesUploaderAndReplyInfo(t *testing.T) {
	rootID := uint(10)
	replyUID := uint(2)
	c := model.Comment{
		ID:            11,
		MaterialID:    5,
		UserID:        2,
		User:          model.User{ID: 2, Nickname: "学长", IsVerified: true},
		RootID:        &rootID,
		ParentID:      &rootID,
		ReplyToUserID: &replyUID,
		ReplyToUser:   &model.User{ID: 3, Nickname: "学妹"},
		Content:       "第二题选 B",
		LikeCount:     8,
		ReplyCount:    0,
		FavoriteCount: 2,
		ShareCount:    1,
	}

	dto := toCommentDTO(&c, 2)
	if !dto.IsUploader {
		t.Fatal("expected IsUploader=true when UserID == uploaderID")
	}
	if dto.ReplyToNickname != "学妹" {
		t.Fatalf("got ReplyToNickname=%q, want 学妹", dto.ReplyToNickname)
	}
	if dto.LikeCount != 8 || dto.FavoriteCount != 2 || dto.ShareCount != 1 {
		t.Fatalf("unexpected counts: %+v", dto)
	}
}

func TestCommentHandlerValidation(t *testing.T) {
	h := NewCommentHandler(nil)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, &model.User{ID: 1, Role: model.RoleUser})
		c.Next()
	})
	r.GET("/materials/:id/comments", h.ListByMaterial)
	r.GET("/comments/:id/replies", h.ListReplies)
	r.POST("/materials/:id/comments", h.Create)
	r.DELETE("/comments/:id", h.Delete)
	r.POST("/comments/:id/like", h.ToggleLike)
	r.POST("/comments/:id/favorite", h.ToggleFavorite)
	r.POST("/comments/:id/share", h.Share)

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"list invalid material id", http.MethodGet, "/materials/abc/comments", ""},
		{"replies invalid comment id", http.MethodGet, "/comments/abc/replies", ""},
		{"create invalid material id", http.MethodPost, "/materials/abc/comments", `{"content":"hi"}`},
		{"create whitespace content", http.MethodPost, "/materials/1/comments", `{"content":"   "}`},
		{"delete invalid id", http.MethodDelete, "/comments/abc", ""},
		{"like invalid id", http.MethodPost, "/comments/abc/like", ""},
		{"favorite invalid id", http.MethodPost, "/comments/abc/favorite", ""},
		{"share invalid id", http.MethodPost, "/comments/abc/share", ""},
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
