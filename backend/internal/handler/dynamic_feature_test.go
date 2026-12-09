package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/model"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestDynamic800CharLimitAndShowDynamicsPrivacy(t *testing.T) {
	db := openFullTestDB(t)
	alice := model.User{
		Email:          "alice-dyn@hrbust.edu.cn",
		PasswordHash:   "hash",
		Nickname:       "AliceDyn",
		Role:           model.RoleUser,
		IsVerified:     true,
		AllowSpaceView: true,
		ShowDynamics:   true,
	}
	bob := model.User{
		Email:          "bob-dyn@hrbust.edu.cn",
		PasswordHash:   "hash",
		Nickname:       "BobDyn",
		Role:           model.RoleUser,
		IsVerified:     true,
		AllowSpaceView: true,
		ShowDynamics:   true,
	}
	if err := db.Create(&alice).Error; err != nil {
		t.Fatalf("create alice: %v", err)
	}
	if err := db.Create(&bob).Error; err != nil {
		t.Fatalf("create bob: %v", err)
	}

	dynH := NewDynamicHandler(db)
	matH := NewMaterialHandler(db, &config.Config{}, nil)
	spaceH := NewUserSpaceHandler(db, matH)
	authH := NewAuthHandler(db, &config.Config{JWTSecret: "secret"}, nil, nil)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/dynamics", func(c *gin.Context) {
		c.Set("currentUser", &alice)
		dynH.Create(c)
	})
	r.GET("/dynamics", func(c *gin.Context) {
		c.Set("currentUser", &bob)
		dynH.List(c)
	})
	r.PATCH("/auth/space-privacy", func(c *gin.Context) {
		c.Set("currentUser", &alice)
		authH.UpdateSpacePrivacy(c)
	})
	r.GET("/users/:id/space", func(c *gin.Context) {
		c.Set("currentUser", &bob)
		spaceH.GetSpace(c)
	})
	r.GET("/users/:id/dynamics", func(c *gin.Context) {
		c.Set("currentUser", &bob)
		spaceH.ListDynamics(c)
	})

	// 1. 801 runes should fail
	tooLong, _ := json.Marshal(map[string]any{"content": strings.Repeat("猫", 801)})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/dynamics", bytes.NewReader(tooLong))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for 801 chars, got %d (%s)", w.Code, w.Body.String())
	}

	// 2. 800 runes should succeed
	okBody, _ := json.Marshal(map[string]any{"content": strings.Repeat("猫", 800)})
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/dynamics", bytes.NewReader(okBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 for 800 chars, got %d (%s)", w.Code, w.Body.String())
	}

	// 3. Default show_dynamics=true allows Bob to see Alice's dynamics
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d/dynamics", alice.ID), nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 when show_dynamics=true, got %d (%s)", w.Code, w.Body.String())
	}

	// 4. Alice disables show_dynamics
	privBody, _ := json.Marshal(map[string]any{"show_dynamics": false})
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/auth/space-privacy", bytes.NewReader(privBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 updating space privacy, got %d (%s)", w.Code, w.Body.String())
	}

	// 5. Bob gets 403 on /users/:id/dynamics and empty list on /dynamics?user_id=...
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d/dynamics", alice.ID), nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when show_dynamics=false, got %d (%s)", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/dynamics?user_id=%d", alice.ID), nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on /dynamics, got %d", w.Code)
	}
	var listResp struct {
		Total int64 `json:"total"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if listResp.Total != 0 {
		t.Fatalf("expected 0 visible dynamics for private user, got %d", listResp.Total)
	}
}

func TestDynamicCommentsNestedAndLikes(t *testing.T) {
	db := openFullTestDB(t)
	alice := model.User{
		Email:        "alice-cmt@hrbust.edu.cn",
		PasswordHash: "hash",
		Nickname:     "AliceCmt",
		Role:         model.RoleUser,
		IsVerified:   true,
	}
	if err := db.Create(&alice).Error; err != nil {
		t.Fatalf("create alice: %v", err)
	}
	dyn := model.DynamicPost{
		UserID:  alice.ID,
		Content: "高数期末复习交流",
		Status:  model.DynamicStatusActive,
	}
	if err := db.Create(&dyn).Error; err != nil {
		t.Fatalf("create dynamic: %v", err)
	}

	dynH := NewDynamicHandler(db)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/dynamics/:id/comments", func(c *gin.Context) {
		c.Set("currentUser", &alice)
		dynH.CreateComment(c)
	})
	r.GET("/dynamics/:id/comments", func(c *gin.Context) {
		c.Set("currentUser", &alice)
		dynH.ListComments(c)
	})
	r.POST("/dynamic-comments/:id/like", func(c *gin.Context) {
		c.Set("currentUser", &alice)
		dynH.ToggleCommentLike(c)
	})
	r.POST("/dynamic-comments/:id/report", func(c *gin.Context) {
		c.Set("currentUser", &alice)
		dynH.ReportComment(c)
	})

	// Create root comment
	body, _ := json.Marshal(map[string]any{"content": "同求重点笔记"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/dynamics/%d/comments", dyn.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create root comment: %d (%s)", w.Code, w.Body.String())
	}
	var rootResp struct {
		Item struct {
			ID uint `json:"id"`
		} `json:"item"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &rootResp)

	// Create nested reply
	replyBody, _ := json.Marshal(map[string]any{"content": "已私信发你", "parent_id": rootResp.Item.ID})
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/dynamics/%d/comments", dyn.ID), bytes.NewReader(replyBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create reply: %d (%s)", w.Code, w.Body.String())
	}

	// Like root comment
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/dynamic-comments/%d/like", rootResp.Item.ID), nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("like comment: %d (%s)", w.Code, w.Body.String())
	}

	// List comments and verify preview_replies + like_count
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/dynamics/%d/comments?sort=hot", dyn.ID), nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("list comments: %d (%s)", w.Code, w.Body.String())
	}
	var listResp struct {
		Total int64 `json:"total"`
		Items []struct {
			LikeCount      int64 `json:"like_count"`
			ReplyCount     int64 `json:"reply_count"`
			LikedByMe      bool  `json:"liked_by_me"`
			PreviewReplies []any `json:"preview_replies"`
		} `json:"items"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &listResp)
	if listResp.Total != 1 || len(listResp.Items) != 1 {
		t.Fatalf("expected 1 root comment, got total=%d len=%d", listResp.Total, len(listResp.Items))
	}
	if !listResp.Items[0].LikedByMe || listResp.Items[0].LikeCount != 1 || listResp.Items[0].ReplyCount != 1 || len(listResp.Items[0].PreviewReplies) != 1 {
		t.Fatalf("unexpected comment state: %+v", listResp.Items[0])
	}
}
