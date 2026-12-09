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

func (h *AgentUploadKeyHandler) Status(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	var key model.AgentUploadKey
	res := h.db.WithContext(c.Request.Context()).
		Select("expires_at").
		Where("user_id = ? AND expires_at > ?", middleware.CurrentUser(c).ID, time.Now().UTC()).
		Limit(1).Find(&key)
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询上传密钥失败"})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusOK, gin.H{"expires_at": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"expires_at": key.ExpiresAt.UTC()})
}

func (h *AgentUploadKeyHandler) Issue(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	token := agentupload.NewKey()
	hash, _ := agentupload.Digest(token)
	key := model.AgentUploadKey{
		UserID:    middleware.CurrentUser(c).ID,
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
	c.JSON(http.StatusCreated, gin.H{"token": token, "expires_at": key.ExpiresAt})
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
