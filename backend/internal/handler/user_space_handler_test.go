package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func openUserSpaceTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite memory db failed: %v", err)
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.Major{},
		&model.Course{},
		&model.CourseMajor{},
		&model.StorageBucket{},
		&model.Material{},
		&model.MaterialLike{},
		&model.MaterialFavorite{},
		&model.Comment{},
		&model.CommentLike{},
		&model.CommentFavorite{},
		&model.Collection{},
		&model.CollectionItem{},
		&model.UserFollow{},
	); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}
	return db
}

func injectViewerMiddleware(viewer *model.User) gin.HandlerFunc {
	return func(c *gin.Context) {
		if viewer != nil {
			c.Set(middleware.ContextUserKey, viewer)
		}
		c.Next()
	}
}

func TestUserSpacePrivacyAndActivity(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openUserSpaceTestDB(t)

	major := model.Major{College: "计算机学院", Code: "080901", Name: "计算机科学与技术"}
	if err := db.Create(&major).Error; err != nil {
		t.Fatal(err)
	}

	alice := model.User{
		Email:        "alice@example.com",
		PasswordHash: "x",
		Nickname:     "Alice",
		MajorID:      &major.ID,
		Grade:        2,
		IsVerified:   true,
	}
	bob := model.User{
		Email:        "bob@example.com",
		PasswordHash: "x",
		Nickname:     "Bob",
		MajorID:      &major.ID,
		Grade:        3,
		IsVerified:   true,
	}
	if err := db.Create(&alice).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&bob).Error; err != nil {
		t.Fatal(err)
	}

	// Verify defaults: AllowSpaceView=true, ShowLikes=false, ShowFavorites=false
	if !alice.AllowSpaceView || alice.ShowLikes || alice.ShowFavorites {
		t.Fatalf("unexpected default privacy flags: allow=%v likes=%v favs=%v",
			alice.AllowSpaceView, alice.ShowLikes, alice.ShowFavorites)
	}

	mat := model.Material{
		Title:      "数据结构复习笔记",
		MajorID:    &major.ID,
		CourseName: "数据结构",
		Grade:      2,
		FileName:   "ds.pdf",
		FileSize:   1024,
		FileExt:    ".pdf",
		BucketID:   "b1",
		StorageKey: "k1",
		UploaderID: alice.ID,
		Status:     model.MaterialStatusActive,
	}
	if err := db.Create(&mat).Error; err != nil {
		t.Fatal(err)
	}

	col := model.Collection{UserID: alice.ID, Title: "期末资料合集", Description: "大二"}
	if err := db.Create(&col).Error; err != nil {
		t.Fatal(err)
	}
	db.Create(&model.CollectionItem{CollectionID: col.ID, MaterialID: mat.ID})

	cmt := model.Comment{
		MaterialID: mat.ID,
		UserID:     bob.ID,
		Content:    "很有用的笔记！",
		Status:     model.CommentStatusActive,
	}
	if err := db.Create(&cmt).Error; err != nil {
		t.Fatal(err)
	}

	db.Create(&model.MaterialLike{UserID: alice.ID, MaterialID: mat.ID})
	db.Create(&model.CommentLike{UserID: alice.ID, CommentID: cmt.ID})
	db.Create(&model.MaterialFavorite{UserID: alice.ID, MaterialID: mat.ID})
	db.Create(&model.CommentFavorite{UserID: alice.ID, CommentID: cmt.ID})

	cfg := &config.Config{}
	matH := NewMaterialHandler(db, cfg, nil)
	spaceH := NewUserSpaceHandler(db, matH)
	authH := NewAuthHandler(db, cfg, nil, nil)

	var currentViewer *model.User
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if currentViewer != nil {
			c.Set(middleware.ContextUserKey, currentViewer)
		}
		c.Next()
	})
	r.GET("/users/:id/space", spaceH.GetSpace)
	r.GET("/users/:id/materials", spaceH.ListMaterials)
	r.GET("/users/:id/collections", spaceH.ListCollections)
	r.GET("/users/:id/likes", spaceH.ListLikes)
	r.GET("/users/:id/favorites", spaceH.ListFavorites)
	r.PATCH("/auth/space-privacy", authH.UpdateSpacePrivacy)

	// 1) Bob can view Alice's space, materials, collections by default
	currentViewer = &bob
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d/space", alice.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for space, got %d: %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d/materials", alice.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for materials, got %d: %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d/collections", alice.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for collections, got %d: %s", w.Code, w.Body.String())
	}

	// 2) Likes & favorites are hidden from Bob initially (403)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d/likes", alice.ID), nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for hidden likes, got %d", w.Code)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d/favorites", alice.ID), nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for hidden favorites, got %d", w.Code)
	}

	// 3) Alice enables show_likes and show_favorites
	currentViewer = &alice
	body, _ := json.Marshal(map[string]bool{"show_likes": true, "show_favorites": true})
	w = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/auth/space-privacy", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 updating privacy, got %d: %s", w.Code, w.Body.String())
	}

	// Now Bob can see both liked/favorited materials and comments
	currentViewer = &bob
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d/likes", alice.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for likes after enabling, got %d: %s", w.Code, w.Body.String())
	}
	var likesResp struct {
		Materials []materialPublicDTO `json:"materials"`
		Comments  []json.RawMessage   `json:"comments"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &likesResp); err != nil {
		t.Fatal(err)
	}
	if len(likesResp.Materials) != 1 || len(likesResp.Comments) != 1 {
		t.Fatalf("expected 1 liked material and 1 liked comment, got %d / %d", len(likesResp.Materials), len(likesResp.Comments))
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d/favorites", alice.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for favorites after enabling, got %d: %s", w.Code, w.Body.String())
	}
	var favResp struct {
		Materials []materialPublicDTO `json:"materials"`
		Comments  []json.RawMessage   `json:"comments"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &favResp); err != nil {
		t.Fatal(err)
	}
	if len(favResp.Materials) != 1 || len(favResp.Comments) != 1 {
		t.Fatalf("expected 1 fav material and 1 fav comment, got %d / %d", len(favResp.Materials), len(favResp.Comments))
	}

	// 4) Alice disables allow_space_view -> Bob is completely blocked (403)
	currentViewer = &alice
	body, _ = json.Marshal(map[string]bool{"allow_space_view": false})
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/auth/space-privacy", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 disabling space view, got %d", w.Code)
	}

	currentViewer = &bob
	for _, ep := range []string{"space", "materials", "collections", "likes", "favorites"} {
		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d/%s", alice.ID, ep), nil))
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for %s when space closed, got %d", ep, w.Code)
		}
	}

	// Alice herself can still preview her own space
	currentViewer = &alice
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d/space", alice.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for self preview, got %d", w.Code)
	}
}

func TestUserFollowToggleAndLists(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openUserSpaceTestDB(t)

	alice := model.User{Email: "alice@example.com", PasswordHash: "x", Nickname: "Alice"}
	bob := model.User{Email: "bob@example.com", PasswordHash: "x", Nickname: "Bob"}
	db.Create(&alice)
	db.Create(&bob)

	spaceH := NewUserSpaceHandler(db, nil)
	var currentViewer *model.User
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if currentViewer != nil {
			c.Set(middleware.ContextUserKey, currentViewer)
		}
		c.Next()
	})
	r.POST("/users/:id/follow", spaceH.ToggleFollow)
	r.GET("/users/:id/following", spaceH.ListFollowing)
	r.GET("/users/:id/followers", spaceH.ListFollowers)

	// Cannot follow self
	currentViewer = &bob
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, fmt.Sprintf("/users/%d/follow", bob.ID), nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 following self, got %d", w.Code)
	}

	// Bob follows Alice
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, fmt.Sprintf("/users/%d/follow", alice.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 following alice, got %d: %s", w.Code, w.Body.String())
	}

	// Check Bob's following list
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d/following", bob.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for following list, got %d", w.Code)
	}
	var listResp struct {
		Items []struct {
			ID          uint `json:"id"`
			IsFollowing bool `json:"is_following"`
		} `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &listResp); err != nil {
		t.Fatal(err)
	}
	if len(listResp.Items) != 1 || listResp.Items[0].ID != alice.ID || !listResp.Items[0].IsFollowing {
		t.Fatalf("unexpected following list: %+v", listResp.Items)
	}

	// Check Alice's followers list
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d/followers", alice.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for followers list, got %d", w.Code)
	}
	if err := json.Unmarshal(w.Body.Bytes(), &listResp); err != nil {
		t.Fatal(err)
	}
	if len(listResp.Items) != 1 || listResp.Items[0].ID != bob.ID {
		t.Fatalf("unexpected followers list: %+v", listResp.Items)
	}

	// Toggle off (unfollow)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, fmt.Sprintf("/users/%d/follow", alice.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 unfollowing alice, got %d", w.Code)
	}
	var toggleResp struct {
		Following     bool  `json:"following"`
		FollowerCount int64 `json:"follower_count"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &toggleResp)
	if toggleResp.Following || toggleResp.FollowerCount != 0 {
		t.Fatalf("expected unfollowed with 0 followers, got %+v", toggleResp)
	}
}
