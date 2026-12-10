package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/notification"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func openNotificationTestDB(t *testing.T) *gorm.DB {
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
		&model.Report{},
		&model.UserFollow{},
		&model.DynamicPost{},
		&model.DynamicComment{},
		&model.Announcement{},
		&model.AnnouncementRead{},
		&model.Notification{},
	); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}
	return db
}

func doJSONReq(r *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		b, _ := json.Marshal(body)
		buf.Write(b)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAnnouncementsLifecycleAndReadTracking(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openNotificationTestDB(t)
	notifSvc := notification.NewService(db, nil)
	notifH := NewNotificationHandler(db, notifSvc)

	admin := model.User{Email: "admin@test.edu", PasswordHash: "x", Nickname: "Admin", Role: model.RoleAdmin, IsVerified: true}
	user := model.User{Email: "u1@test.edu", PasswordHash: "x", Nickname: "Alice", Role: model.RoleUser, IsVerified: true}
	db.Create(&admin)
	db.Create(&user)

	var currentUser *model.User
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if currentUser != nil {
			c.Set(middleware.ContextUserKey, currentUser)
		}
		c.Next()
	})
	r.GET("/api/announcements", notifH.ListAnnouncements)
	r.GET("/api/notifications/summary", notifH.Summary)
	r.POST("/api/announcements/:id/read", notifH.MarkAnnouncementRead)
	r.POST("/api/announcements/read-all", notifH.MarkAllAnnouncementsRead)

	adminGroup := r.Group("/api/admin")
	adminGroup.Use(middleware.AdminRequired())
	{
		adminGroup.POST("/announcements", notifH.AdminCreateAnnouncement)
		adminGroup.PATCH("/announcements/:id", notifH.AdminUpdateAnnouncement)
		adminGroup.DELETE("/announcements/:id", notifH.AdminDeleteAnnouncement)
	}

	// Non-admin cannot create announcement
	currentUser = &user
	w := doJSONReq(r, "POST", "/api/admin/announcements", map[string]any{
		"title": "Nope", "content": "Forbidden", "is_published": true,
	})
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin, got %d", w.Code)
	}

	// Admin creates draft, normal published, and pinned published
	currentUser = &admin
	w = doJSONReq(r, "POST", "/api/admin/announcements", map[string]any{
		"title": "草稿公告", "content": "未发布", "level": "info", "is_pinned": false, "is_published": false,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create draft failed: %d %s", w.Code, w.Body.String())
	}
	w = doJSONReq(r, "POST", "/api/admin/announcements", map[string]any{
		"title": "普通公告", "content": "正文1", "level": "info", "is_pinned": false, "is_published": true,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create normal failed: %d", w.Code)
	}
	w = doJSONReq(r, "POST", "/api/admin/announcements", map[string]any{
		"title": "置顶重要公告", "content": "正文2", "level": "important", "is_pinned": true, "is_published": true,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create pinned failed: %d", w.Code)
	}

	// Public list returns 2 published announcements, pinned first
	currentUser = &user
	w = doJSONReq(r, "GET", "/api/announcements", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("list announcements failed: %d", w.Code)
	}
	var listResp struct {
		Items []announcementDTO `json:"items"`
		Total int64             `json:"total"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &listResp)
	if listResp.Total != 2 || len(listResp.Items) != 2 {
		t.Fatalf("expected 2 published announcements, got %d", listResp.Total)
	}
	if listResp.Items[0].Title != "置顶重要公告" || !listResp.Items[0].IsPinned {
		t.Fatalf("expected pinned announcement first, got %+v", listResp.Items[0])
	}

	// Summary shows 2 unread announcements
	w = doJSONReq(r, "GET", "/api/notifications/summary", nil)
	var sumResp struct {
		UnreadAnnouncements int64 `json:"unread_announcements"`
		TotalUnread         int64 `json:"total_unread"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &sumResp)
	if sumResp.UnreadAnnouncements != 2 {
		t.Fatalf("expected 2 unread announcements, got %d", sumResp.UnreadAnnouncements)
	}

	// Mark first announcement read
	w = doJSONReq(r, "POST", fmt.Sprintf("/api/announcements/%d/read", listResp.Items[0].ID), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("mark read failed: %d", w.Code)
	}
	w = doJSONReq(r, "GET", "/api/notifications/summary", nil)
	_ = json.Unmarshal(w.Body.Bytes(), &sumResp)
	if sumResp.UnreadAnnouncements != 1 {
		t.Fatalf("expected 1 unread announcement after read, got %d", sumResp.UnreadAnnouncements)
	}

	// Mark all announcements read
	w = doJSONReq(r, "POST", "/api/announcements/read-all", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("mark all read failed: %d", w.Code)
	}
	w = doJSONReq(r, "GET", "/api/notifications/summary", nil)
	_ = json.Unmarshal(w.Body.Bytes(), &sumResp)
	if sumResp.UnreadAnnouncements != 0 {
		t.Fatalf("expected 0 unread announcements, got %d", sumResp.UnreadAnnouncements)
	}
}

func TestNotificationTriggersAndInboxIsolation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openNotificationTestDB(t)
	notifSvc := notification.NewService(db, nil)

	cfg := &config.Config{}
	matH := NewMaterialHandler(db, cfg, nil).WithNotification(notifSvc)
	cmtH := NewCommentHandler(db).WithNotification(notifSvc)
	userSpaceH := NewUserSpaceHandler(db, matH).WithNotification(notifSvc)
	adminH := NewAdminHandler(db, nil, nil).WithNotification(notifSvc)
	notifH := NewNotificationHandler(db, notifSvc)

	admin := model.User{Email: "admin@test.edu", PasswordHash: "x", Nickname: "Admin", Role: model.RoleAdmin, IsVerified: true}
	author := model.User{Email: "author@test.edu", PasswordHash: "x", Nickname: "Author", Role: model.RoleUser, IsVerified: true}
	actor := model.User{Email: "actor@test.edu", PasswordHash: "x", Nickname: "Bob", Role: model.RoleUser, IsVerified: true}
	db.Create(&admin)
	db.Create(&author)
	db.Create(&actor)

	mat := model.Material{
		Category:   model.MaterialCategoryCourse,
		Title:      "高数期末复习笔记",
		FileName:   "calc.pdf",
		FileSize:   1024,
		FileExt:    "pdf",
		BucketID:   "b1",
		StorageKey: "k1",
		UploaderID: author.ID,
		Status:     model.MaterialStatusActive,
	}
	db.Create(&mat)

	cmt := model.Comment{
		MaterialID: mat.ID,
		UserID:     author.ID,
		Content:    "重点公式整理在第三页",
		Status:     model.CommentStatusActive,
	}
	db.Create(&cmt)

	var currentUser *model.User
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if currentUser != nil {
			c.Set(middleware.ContextUserKey, currentUser)
		}
		c.Next()
	})
	r.POST("/api/materials/:id/favorite", matH.ToggleFavorite)
	r.POST("/api/comments/:id/favorite", cmtH.ToggleFavorite)
	r.POST("/api/materials/:id/comments", cmtH.Create)
	r.POST("/api/users/:id/follow", userSpaceH.ToggleFollow)
	r.GET("/api/notifications", notifH.ListNotifications)
	r.GET("/api/notifications/summary", notifH.Summary)
	r.POST("/api/notifications/:id/read", notifH.MarkNotificationRead)
	r.POST("/api/notifications/read-all", notifH.MarkAllNotificationsRead)
	r.DELETE("/api/notifications/:id", notifH.DeleteNotification)

	adminGroup := r.Group("/api/admin")
	adminGroup.Use(middleware.AdminRequired())
	{
		adminGroup.PATCH("/materials/:id/feature", adminH.SetMaterialFeatured)
		adminGroup.PATCH("/users/:id/featured-author", adminH.SetUserFeaturedAuthor)
		adminGroup.POST("/notifications/send", notifH.AdminSendNotification)
		adminGroup.GET("/notifications/sent", notifH.AdminListSentNotifications)
	}

	// 1. Self-favorite should NOT create notification
	currentUser = &author
	w := doJSONReq(r, "POST", fmt.Sprintf("/api/materials/%d/favorite", mat.ID), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("self favorite failed: %d", w.Code)
	}

	// 2. Bob favorites material -> triggers material_favorited; unfavorite & re-favorite -> deduplicated
	currentUser = &actor
	doJSONReq(r, "POST", fmt.Sprintf("/api/materials/%d/favorite", mat.ID), nil)
	doJSONReq(r, "POST", fmt.Sprintf("/api/materials/%d/favorite", mat.ID), nil)
	doJSONReq(r, "POST", fmt.Sprintf("/api/materials/%d/favorite", mat.ID), nil)

	// 3. Bob favorites comment -> triggers comment_favorited
	doJSONReq(r, "POST", fmt.Sprintf("/api/comments/%d/favorite", cmt.ID), nil)

	// 4. Bob comments on material -> triggers material_commented
	doJSONReq(r, "POST", fmt.Sprintf("/api/materials/%d/comments", mat.ID), map[string]any{
		"content": "感谢分享！",
	})

	// 5. Bob follows author -> triggers user_followed
	doJSONReq(r, "POST", fmt.Sprintf("/api/users/%d/follow", author.ID), nil)

	// 6. Admin sets material featured, user featured author, and sends system notice
	currentUser = &admin
	doJSONReq(r, "PATCH", fmt.Sprintf("/api/admin/materials/%d/feature", mat.ID), map[string]any{"is_featured": true})
	doJSONReq(r, "PATCH", fmt.Sprintf("/api/admin/users/%d/featured-author", author.ID), map[string]any{"is_featured_author": true})
	w = doJSONReq(r, "POST", "/api/admin/notifications/send", map[string]any{
		"recipient_ids": []uint{author.ID},
		"title":         "官方致谢",
		"content":       "感谢持续贡献优质资料！",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("admin send notice failed: %d %s", w.Code, w.Body.String())
	}

	// Verify author's inbox has 7 notifications (deduped favorite = 1)
	currentUser = &author
	w = doJSONReq(r, "GET", "/api/notifications", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("list notifications failed: %d", w.Code)
	}
	var inboxResp struct {
		Items []notificationDTO `json:"items"`
		Total int64             `json:"total"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &inboxResp)
	if inboxResp.Total != 7 {
		t.Fatalf("expected 7 notifications for author, got %d", inboxResp.Total)
	}

	// Verify category filter works
	w = doJSONReq(r, "GET", "/api/notifications?category=featured", nil)
	var featResp struct {
		Total int64 `json:"total"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &featResp)
	if featResp.Total != 4 {
		t.Fatalf("expected 4 featured/favorited notifications, got %d", featResp.Total)
	}

	// Verify isolation: Bob cannot mark or delete Author's notification
	targetNotifID := inboxResp.Items[0].ID
	currentUser = &actor
	w = doJSONReq(r, "POST", fmt.Sprintf("/api/notifications/%d/read", targetNotifID), nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when actor reads author's notification, got %d", w.Code)
	}
	w = doJSONReq(r, "DELETE", fmt.Sprintf("/api/notifications/%d", targetNotifID), nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when actor deletes author's notification, got %d", w.Code)
	}

	// Author marks one read, then marks all read
	currentUser = &author
	w = doJSONReq(r, "POST", fmt.Sprintf("/api/notifications/%d/read", targetNotifID), nil)
	if w.Code != http.StatusOK {
		t.Fatalf("author mark read failed: %d", w.Code)
	}
	w = doJSONReq(r, "POST", "/api/notifications/read-all", map[string]any{"category": "all"})
	if w.Code != http.StatusOK {
		t.Fatalf("author mark all read failed: %d", w.Code)
	}
	w = doJSONReq(r, "GET", "/api/notifications/summary", nil)
	var sumResp struct {
		UnreadNotifications int64 `json:"unread_notifications"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &sumResp)
	if sumResp.UnreadNotifications != 0 {
		t.Fatalf("expected 0 unread notifications, got %d", sumResp.UnreadNotifications)
	}
}
