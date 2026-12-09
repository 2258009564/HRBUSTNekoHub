package handler

import (
	"hrbust-nekohub/internal/agentupload"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AgentUploadKeyHandler struct {
	db *gorm.DB
}

func NewAgentUploadKeyHandler(db *gorm.DB) *AgentUploadKeyHandler {
	return &AgentUploadKeyHandler{db: db}
}

func agentCapabilities(user *model.User) (canDownload bool, canUpload bool) {
	if user == nil {
		return false, false
	}
	return true, user.IsVerified && !user.IsBanned
}

func (h *AgentUploadKeyHandler) Status(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	user := middleware.CurrentUser(c)
	canDownload, canUpload := agentCapabilities(user)
	var key model.AgentUploadKey
	res := h.db.WithContext(c.Request.Context()).
		Select("expires_at").
		Where("user_id = ? AND expires_at > ?", user.ID, time.Now().UTC()).
		Limit(1).Find(&key)
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询上传密钥失败"})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusOK, gin.H{
			"expires_at":   nil,
			"can_download": canDownload,
			"can_upload":   canUpload,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"expires_at":   key.ExpiresAt.UTC(),
		"can_download": canDownload,
		"can_upload":   canUpload,
	})
}

func (h *AgentUploadKeyHandler) Issue(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	user := middleware.CurrentUser(c)
	canDownload, canUpload := agentCapabilities(user)
	token := agentupload.NewKey()
	hash, _ := agentupload.Digest(token)
	key := model.AgentUploadKey{
		UserID:    user.ID,
		TokenHash: hash,
		ExpiresAt: time.Now().UTC().Add(agentupload.TTL),
	}
	if err := h.db.WithContext(c.Request.Context()).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"token_hash", "expires_at"}),
	}).Create(&key).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成上传密钥失败"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"token":        token,
		"expires_at":   key.ExpiresAt,
		"can_download": canDownload,
		"can_upload":   canUpload,
	})
}

func (h *AgentUploadKeyHandler) Revoke(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if err := h.db.WithContext(c.Request.Context()).
		Where("user_id = ?", middleware.CurrentUser(c).ID).
		Delete(&model.AgentUploadKey{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "撤销上传密钥失败"})
		return
	}
	c.Status(http.StatusNoContent)
}

// Me returns a safe profile & capability summary for an Agent authenticated with nh_up_... key.
func (h *AgentUploadKeyHandler) Me(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	user := middleware.CurrentUser(c)
	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请提供有效的 Agent 密钥"})
		return
	}
	canDownload, canUpload := agentCapabilities(user)
	var majorName, college string
	if user.Major != nil {
		majorName = user.Major.Name
		college = user.Major.College
	}

	var key model.AgentUploadKey
	var keyExpiresAt *time.Time
	res := h.db.WithContext(c.Request.Context()).
		Select("expires_at").
		Where("user_id = ? AND expires_at > ?", user.ID, time.Now().UTC()).
		Limit(1).Find(&key)
	if res.Error == nil && res.RowsAffected > 0 {
		exp := key.ExpiresAt.UTC()
		keyExpiresAt = &exp
	}

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":          user.ID,
			"nickname":    user.Nickname,
			"major_id":    user.MajorID,
			"major_name":  majorName,
			"college":     college,
			"grade":       user.Grade,
			"role":        user.Role,
			"is_verified": user.IsVerified,
			"is_banned":   user.IsBanned,
			"badge":       user.BadgeKind(),
			"badge_label": user.BadgeLabel(),
		},
		"can_download":   canDownload,
		"can_upload":     canUpload,
		"key_expires_at": keyExpiresAt,
	})
}
