package middleware

import (
	"hrbust-nekohub/internal/agentupload"
	"hrbust-nekohub/internal/model"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AgentUploadAuth resolves an upload key to its current account state.
func AgentUploadAuth(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		bearer, hasBearer := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		hash, valid := agentupload.Digest(strings.TrimSpace(bearer))
		if !hasBearer || !valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请提供有效的 Agent 上传密钥"})
			return
		}

		var key model.AgentUploadKey
		res := db.WithContext(c.Request.Context()).Joins("User").
			Where("agent_upload_keys.token_hash = ? AND agent_upload_keys.expires_at > ?", hash, time.Now().UTC()).
			Limit(1).Find(&key)
		if res.Error != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "上传密钥验证暂不可用"})
			return
		}
		if res.RowsAffected == 0 || key.User.ID == 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "上传密钥无效、过期或已撤销"})
			return
		}
		c.Set(ContextUserKey, &key.User)
		c.Next()
	}
}
