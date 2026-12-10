package handler

import (
	"encoding/json"
	"errors"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/notification"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type NotificationHandler struct {
	db       *gorm.DB
	notifSvc *notification.Service
}

func NewNotificationHandler(db *gorm.DB, notifSvc *notification.Service) *NotificationHandler {
	return &NotificationHandler{db: db, notifSvc: notifSvc}
}

type announcementDTO struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Content     string     `json:"content"`
	Level       string     `json:"level"`
	IsPinned    bool       `json:"is_pinned"`
	IsPublished bool       `json:"is_published"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	IsRead      bool       `json:"is_read"`
	CreatedBy   uint       `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type notificationDTO struct {
	ID         uint           `json:"id"`
	ActorID    *uint          `json:"actor_id,omitempty"`
	ActorName  string         `json:"actor_name"`
	Type       string         `json:"type"`
	Category   string         `json:"category"`
	Title      string         `json:"title"`
	Content    string         `json:"content"`
	TargetType string         `json:"target_type"`
	TargetID   uint           `json:"target_id"`
	Extra      map[string]any `json:"extra,omitempty"`
	IsRead     bool           `json:"is_read"`
	ReadAt     *time.Time     `json:"read_at,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
}

func toNotificationDTO(n model.Notification) notificationDTO {
	var extra map[string]any
	if strings.TrimSpace(n.ExtraJSON) != "" {
		_ = json.Unmarshal([]byte(n.ExtraJSON), &extra)
	}
	return notificationDTO{
		ID:         n.ID,
		ActorID:    n.ActorID,
		ActorName:  n.ActorName,
		Type:       n.Type,
		Category:   n.Category,
		Title:      n.Title,
		Content:    n.Content,
		TargetType: n.TargetType,
		TargetID:   n.TargetID,
		Extra:      extra,
		IsRead:     n.IsRead,
		ReadAt:     n.ReadAt,
		CreatedAt:  n.CreatedAt,
	}
}

func normalizeAnnouncementLevel(raw string) string {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case model.AnnouncementLevelImportant:
		return model.AnnouncementLevelImportant
	case model.AnnouncementLevelFeature:
		return model.AnnouncementLevelFeature
	default:
		return model.AnnouncementLevelInfo
	}
}

// ListAnnouncements returns published platform announcements (public, with is_read for authed users).
func (h *NotificationHandler) ListAnnouncements(c *gin.Context) {
	params := parseListParams(c, map[string]string{"published_at": "published_at"}, "published_at")
	var total int64
	base := h.db.Model(&model.Announcement{}).Where("is_published = ?", true)
	if err := base.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询公告失败"})
		return
	}

	var rows []model.Announcement
	if err := base.Order("is_pinned DESC, COALESCE(published_at, created_at) DESC, id DESC").
		Offset((params.Page - 1) * params.PageSize).
		Limit(params.PageSize).
		Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询公告失败"})
		return
	}

	readSet := make(map[uint]bool)
	if user := middleware.CurrentUser(c); user != nil && len(rows) > 0 {
		ids := make([]uint, 0, len(rows))
		for _, a := range rows {
			ids = append(ids, a.ID)
		}
		var readIDs []uint
		if err := h.db.Model(&model.AnnouncementRead{}).
			Where("user_id = ? AND announcement_id IN ?", user.ID, ids).
			Pluck("announcement_id", &readIDs).Error; err == nil {
			for _, id := range readIDs {
				readSet[id] = true
			}
		}
	}

	items := make([]announcementDTO, 0, len(rows))
	for _, a := range rows {
		items = append(items, announcementDTO{
			ID:          a.ID,
			Title:       a.Title,
			Content:     a.Content,
			Level:       a.Level,
			IsPinned:    a.IsPinned,
			IsPublished: a.IsPublished,
			PublishedAt: a.PublishedAt,
			IsRead:      readSet[a.ID],
			CreatedBy:   a.CreatedBy,
			CreatedAt:   a.CreatedAt,
			UpdatedAt:   a.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     total,
		"page":      params.Page,
		"page_size": params.PageSize,
	})
}

// GetAnnouncement returns a single published announcement.
func (h *NotificationHandler) GetAnnouncement(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的公告 ID"})
		return
	}

	var a model.Announcement
	if err := h.db.Where("id = ? AND is_published = ?", id, true).First(&a).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "公告不存在或未发布"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询公告失败"})
		return
	}

	isRead := false
	if user := middleware.CurrentUser(c); user != nil {
		var count int64
		if err := h.db.Model(&model.AnnouncementRead{}).
			Where("user_id = ? AND announcement_id = ?", user.ID, a.ID).
			Count(&count).Error; err == nil && count > 0 {
			isRead = true
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"announcement": announcementDTO{
			ID:          a.ID,
			Title:       a.Title,
			Content:     a.Content,
			Level:       a.Level,
			IsPinned:    a.IsPinned,
			IsPublished: a.IsPublished,
			PublishedAt: a.PublishedAt,
			IsRead:      isRead,
			CreatedBy:   a.CreatedBy,
			CreatedAt:   a.CreatedAt,
			UpdatedAt:   a.UpdatedAt,
		},
	})
}

// MarkAnnouncementRead marks a published announcement as read for the current user.
func (h *NotificationHandler) MarkAnnouncementRead(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的公告 ID"})
		return
	}
	user := middleware.CurrentUser(c)

	var a model.Announcement
	if err := h.db.Where("id = ? AND is_published = ?", id, true).First(&a).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "公告不存在或未发布"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询公告失败"})
		return
	}

	rec := model.AnnouncementRead{
		UserID:         user.ID,
		AnnouncementID: a.ID,
		ReadAt:         time.Now(),
	}
	if err := h.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&rec).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "标记已读失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// MarkAllAnnouncementsRead marks all currently published announcements as read.
func (h *NotificationHandler) MarkAllAnnouncementsRead(c *gin.Context) {
	user := middleware.CurrentUser(c)
	var unreadIDs []uint
	if err := h.db.Model(&model.Announcement{}).
		Where("is_published = ? AND id NOT IN (?)",
			true,
			h.db.Model(&model.AnnouncementRead{}).Select("announcement_id").Where("user_id = ?", user.ID),
		).
		Pluck("id", &unreadIDs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "标记全部公告已读失败"})
		return
	}
	if len(unreadIDs) > 0 {
		now := time.Now()
		records := make([]model.AnnouncementRead, 0, len(unreadIDs))
		for _, aid := range unreadIDs {
			records = append(records, model.AnnouncementRead{
				UserID:         user.ID,
				AnnouncementID: aid,
				ReadAt:         now,
			})
		}
		if err := h.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&records).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "标记全部公告已读失败"})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "marked": len(unreadIDs)})
}

// Summary returns unread notification and announcement counts for the current user.
func (h *NotificationHandler) Summary(c *gin.Context) {
	user := middleware.CurrentUser(c)

	var unreadNotifs int64
	if err := h.db.Model(&model.Notification{}).
		Where("recipient_id = ? AND is_read = ?", user.ID, false).
		Count(&unreadNotifs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询未读数量失败"})
		return
	}

	var unreadAnnouncements int64
	if err := h.db.Model(&model.Announcement{}).
		Where("is_published = ? AND id NOT IN (?)",
			true,
			h.db.Model(&model.AnnouncementRead{}).Select("announcement_id").Where("user_id = ?", user.ID),
		).
		Count(&unreadAnnouncements).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询未读公告失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"unread_notifications": unreadNotifs,
		"unread_announcements": unreadAnnouncements,
		"total_unread":         unreadNotifs + unreadAnnouncements,
	})
}

// ListNotifications returns paginated site inbox notifications for the current user.
func (h *NotificationHandler) ListNotifications(c *gin.Context) {
	user := middleware.CurrentUser(c)
	params := parseListParams(c, map[string]string{"created_at": "created_at"}, "created_at")

	q := h.db.Model(&model.Notification{}).Where("recipient_id = ?", user.ID)
	if cat := strings.TrimSpace(c.Query("category")); cat != "" && cat != "all" {
		q = q.Where("category = ?", cat)
	}
	if strings.TrimSpace(c.Query("unread_only")) == "true" {
		q = q.Where("is_read = ?", false)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询站内信失败"})
		return
	}

	var rows []model.Notification
	if err := q.Order("created_at DESC, id DESC").
		Offset((params.Page - 1) * params.PageSize).
		Limit(params.PageSize).
		Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询站内信失败"})
		return
	}

	items := make([]notificationDTO, 0, len(rows))
	for _, n := range rows {
		items = append(items, toNotificationDTO(n))
	}

	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     total,
		"page":      params.Page,
		"page_size": params.PageSize,
	})
}

// MarkNotificationRead marks a single notification as read.
func (h *NotificationHandler) MarkNotificationRead(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的通知 ID"})
		return
	}
	user := middleware.CurrentUser(c)
	now := time.Now()
	res := h.db.Model(&model.Notification{}).
		Where("id = ? AND recipient_id = ?", id, user.ID).
		Updates(map[string]any{"is_read": true, "read_at": &now})
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "标记已读失败"})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "通知不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

type readAllNotificationsReq struct {
	Category string `json:"category"`
}

// MarkAllNotificationsRead marks all notifications (or a specific category) as read.
func (h *NotificationHandler) MarkAllNotificationsRead(c *gin.Context) {
	user := middleware.CurrentUser(c)
	var req readAllNotificationsReq
	_ = c.ShouldBindJSON(&req)

	now := time.Now()
	q := h.db.Model(&model.Notification{}).
		Where("recipient_id = ? AND is_read = ?", user.ID, false)
	if cat := strings.TrimSpace(req.Category); cat != "" && cat != "all" {
		q = q.Where("category = ?", cat)
	}
	res := q.Updates(map[string]any{"is_read": true, "read_at": &now})
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "全部标为已读失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "marked": res.RowsAffected})
}

// DeleteNotification deletes a single notification from the current user's inbox.
func (h *NotificationHandler) DeleteNotification(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的通知 ID"})
		return
	}
	user := middleware.CurrentUser(c)
	res := h.db.Where("id = ? AND recipient_id = ?", id, user.ID).Delete(&model.Notification{})
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除通知失败"})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "通知不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// --- Admin Endpoints ---

// AdminListAnnouncements lists all announcements (including unpublished drafts) for admins.
func (h *NotificationHandler) AdminListAnnouncements(c *gin.Context) {
	params := parseListParams(c, map[string]string{"created_at": "created_at", "published_at": "published_at"}, "created_at")
	q := h.db.Model(&model.Announcement{})
	if kw := strings.TrimSpace(c.Query("q")); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("title LIKE ? OR content LIKE ?", like, like)
	}
	switch strings.TrimSpace(c.Query("is_published")) {
	case "true":
		q = q.Where("is_published = ?", true)
	case "false":
		q = q.Where("is_published = ?", false)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询公告列表失败"})
		return
	}

	var rows []model.Announcement
	if err := q.Order("is_pinned DESC, created_at DESC, id DESC").
		Offset((params.Page - 1) * params.PageSize).
		Limit(params.PageSize).
		Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询公告列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":     rows,
		"total":     total,
		"page":      params.Page,
		"page_size": params.PageSize,
	})
}

type adminAnnouncementReq struct {
	Title       string `json:"title" binding:"required"`
	Content     string `json:"content" binding:"required"`
	Level       string `json:"level"`
	IsPinned    bool   `json:"is_pinned"`
	IsPublished bool   `json:"is_published"`
}

func (h *NotificationHandler) AdminCreateAnnouncement(c *gin.Context) {
	var req adminAnnouncementReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写公告标题和正文"})
		return
	}
	title := strings.TrimSpace(req.Title)
	content := strings.TrimSpace(req.Content)
	if title == "" || content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "公告标题和正文不能为空"})
		return
	}
	admin := middleware.CurrentUser(c)
	var publishedAt *time.Time
	if req.IsPublished {
		now := time.Now()
		publishedAt = &now
	}

	ann := model.Announcement{
		Title:       title,
		Content:     content,
		Level:       normalizeAnnouncementLevel(req.Level),
		IsPinned:    req.IsPinned,
		IsPublished: req.IsPublished,
		PublishedAt: publishedAt,
		CreatedBy:   admin.ID,
	}
	if err := h.db.Select("*").Create(&ann).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建公告失败"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"announcement": ann})
}

type adminUpdateAnnouncementReq struct {
	Title       *string `json:"title"`
	Content     *string `json:"content"`
	Level       *string `json:"level"`
	IsPinned    *bool   `json:"is_pinned"`
	IsPublished *bool   `json:"is_published"`
}

func (h *NotificationHandler) AdminUpdateAnnouncement(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的公告 ID"})
		return
	}
	var req adminUpdateAnnouncementReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	var ann model.Announcement
	if err := h.db.First(&ann, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "公告不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询公告失败"})
		return
	}

	admin := middleware.CurrentUser(c)
	updates := map[string]any{"updated_by": admin.ID}
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "公告标题不能为空"})
			return
		}
		updates["title"] = t
	}
	if req.Content != nil {
		ct := strings.TrimSpace(*req.Content)
		if ct == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "公告正文不能为空"})
			return
		}
		updates["content"] = ct
	}
	if req.Level != nil {
		updates["level"] = normalizeAnnouncementLevel(*req.Level)
	}
	if req.IsPinned != nil {
		updates["is_pinned"] = *req.IsPinned
	}
	if req.IsPublished != nil {
		updates["is_published"] = *req.IsPublished
		if *req.IsPublished && ann.PublishedAt == nil {
			now := time.Now()
			updates["published_at"] = &now
		}
	}

	if err := h.db.Model(&ann).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新公告失败"})
		return
	}
	_ = h.db.First(&ann, ann.ID).Error
	c.JSON(http.StatusOK, gin.H{"announcement": ann})
}

func (h *NotificationHandler) AdminDeleteAnnouncement(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的公告 ID"})
		return
	}
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("announcement_id = ?", id).Delete(&model.AnnouncementRead{}).Error; err != nil {
			return err
		}
		res := tx.Delete(&model.Announcement{}, id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	}); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "公告不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除公告失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

type adminSendNotificationReq struct {
	RecipientIDs []uint `json:"recipient_ids" binding:"required,min=1,max=100"`
	Title        string `json:"title" binding:"required"`
	Content      string `json:"content" binding:"required"`
}

// AdminSendNotification sends a one-way official system_notice to specific users.
func (h *NotificationHandler) AdminSendNotification(c *gin.Context) {
	var req adminSendNotificationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择接收用户并填写标题与内容（单次最多 100 人）"})
		return
	}
	title := strings.TrimSpace(req.Title)
	content := strings.TrimSpace(req.Content)
	if title == "" || content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "站内信标题和内容不能为空"})
		return
	}

	uniqueIDs := make([]uint, 0, len(req.RecipientIDs))
	seen := make(map[uint]bool, len(req.RecipientIDs))
	for _, id := range req.RecipientIDs {
		if id > 0 && !seen[id] {
			seen[id] = true
			uniqueIDs = append(uniqueIDs, id)
		}
	}
	if len(uniqueIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供有效的接收用户 ID"})
		return
	}

	var existingIDs []uint
	if err := h.db.Model(&model.User{}).Where("id IN ?", uniqueIDs).Pluck("id", &existingIDs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "校验接收用户失败"})
		return
	}
	existingSet := make(map[uint]bool, len(existingIDs))
	for _, id := range existingIDs {
		existingSet[id] = true
	}

	admin := middleware.CurrentUser(c)
	adminID := admin.ID
	sentCount := 0
	skippedIDs := make([]uint, 0)

	for _, uid := range uniqueIDs {
		if !existingSet[uid] {
			skippedIDs = append(skippedIDs, uid)
			continue
		}
		if h.notifSvc != nil {
			h.notifSvc.Deliver(c.Request.Context(), notification.DeliverInput{
				RecipientID:      uid,
				ActorName:        "官方通知",
				Type:             model.NotificationTypeSystemNotice,
				Category:         model.NotificationCategorySystem,
				Title:            title,
				Content:          content,
				TargetType:       "system",
				TargetID:         0,
				CreatedByAdminID: &adminID,
			})
		} else {
			_ = h.db.Create(&model.Notification{
				RecipientID:      uid,
				ActorName:        "官方通知",
				Type:             model.NotificationTypeSystemNotice,
				Category:         model.NotificationCategorySystem,
				Title:            title,
				Content:          content,
				TargetType:       "system",
				CreatedByAdminID: &adminID,
			}).Error
		}
		sentCount++
	}

	c.JSON(http.StatusOK, gin.H{
		"sent_count":  sentCount,
		"skipped_ids": skippedIDs,
	})
}

type adminSentNotificationItem struct {
	ID                uint      `json:"id"`
	RecipientID       uint      `json:"recipient_id"`
	RecipientNickname string    `json:"recipient_nickname"`
	RecipientEmail    string    `json:"recipient_email"`
	Title             string    `json:"title"`
	Content           string    `json:"content"`
	IsRead            bool      `json:"is_read"`
	CreatedByAdminID  *uint     `json:"created_by_admin_id,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

// AdminListSentNotifications lists official system notices sent by admins.
func (h *NotificationHandler) AdminListSentNotifications(c *gin.Context) {
	params := parseListParams(c, map[string]string{"created_at": "created_at"}, "created_at")
	q := h.db.Model(&model.Notification{}).
		Where("type = ? AND created_by_admin_id IS NOT NULL", model.NotificationTypeSystemNotice)

	if kw := strings.TrimSpace(c.Query("q")); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("title LIKE ? OR content LIKE ?", like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询发送记录失败"})
		return
	}

	var rows []model.Notification
	if err := q.Order("created_at DESC, id DESC").
		Offset((params.Page - 1) * params.PageSize).
		Limit(params.PageSize).
		Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询发送记录失败"})
		return
	}

	userMap := make(map[uint]model.User)
	if len(rows) > 0 {
		uidSet := make(map[uint]bool)
		uids := make([]uint, 0, len(rows))
		for _, r := range rows {
			if !uidSet[r.RecipientID] {
				uidSet[r.RecipientID] = true
				uids = append(uids, r.RecipientID)
			}
		}
		var users []model.User
		if err := h.db.Select("id, nickname, email").Where("id IN ?", uids).Find(&users).Error; err == nil {
			for _, u := range users {
				userMap[u.ID] = u
			}
		}
	}

	items := make([]adminSentNotificationItem, 0, len(rows))
	for _, r := range rows {
		u := userMap[r.RecipientID]
		items = append(items, adminSentNotificationItem{
			ID:                r.ID,
			RecipientID:       r.RecipientID,
			RecipientNickname: u.Nickname,
			RecipientEmail:    u.Email,
			Title:             r.Title,
			Content:           r.Content,
			IsRead:            r.IsRead,
			CreatedByAdminID:  r.CreatedByAdminID,
			CreatedAt:         r.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     total,
		"page":      params.Page,
		"page_size": params.PageSize,
	})
}
