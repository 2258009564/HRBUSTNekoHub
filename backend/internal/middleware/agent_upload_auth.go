package middleware

import (
	"context"
	"hrbust-nekohub/internal/agentupload"
	"hrbust-nekohub/internal/model"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type preAuthAgentUserKey struct{}

// WithPreAuthenticatedAgentUser attaches an already live-validated Agent user onto ctx for internal dispatch.
func WithPreAuthenticatedAgentUser(ctx context.Context, user *model.User) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if user == nil {
		return ctx
	}
	return context.WithValue(ctx, preAuthAgentUserKey{}, user)
}

// PreAuthenticatedAgentUser extracts a pre-authenticated Agent user from ctx if present.
func PreAuthenticatedAgentUser(ctx context.Context) *model.User {
	if ctx == nil {
		return nil
	}
	user, _ := ctx.Value(preAuthAgentUserKey{}).(*model.User)
	return user
}

// ResolveAgentKeyUser validates a raw nh_up_... key and resolves its current account state.
func ResolveAgentKeyUser(ctx context.Context, db *gorm.DB, rawKey string) (*model.User, string, time.Time, int, string) {
	hash, valid := agentupload.Digest(strings.TrimSpace(rawKey))
	if !valid {
		return nil, "", time.Time{}, http.StatusUnauthorized, "请提供有效的 Agent 上传密钥"
	}
	user, expiresAt, status, errMsg := ResolveAgentKeyUserByHash(ctx, db, hash)
	if status != 0 {
		return nil, "", time.Time{}, status, errMsg
	}
	return user, hash, expiresAt, 0, ""
}

// ResolveAgentKeyUserByHash resolves a stored SHA-256 token hash to its live account state.
func ResolveAgentKeyUserByHash(ctx context.Context, db *gorm.DB, tokenHash string) (*model.User, time.Time, int, string) {
	if db == nil || len(tokenHash) != 64 {
		return nil, time.Time{}, http.StatusUnauthorized, "上传密钥无效、过期或已撤销"
	}
	var key model.AgentUploadKey
	res := db.WithContext(ctx).Preload("User").Preload("User.Major").
		Where("token_hash = ? AND expires_at > ?", tokenHash, time.Now().UTC()).
		Limit(1).Find(&key)
	if res.Error != nil {
		return nil, time.Time{}, http.StatusInternalServerError, "上传密钥验证暂不可用"
	}
	if res.RowsAffected == 0 || key.User.ID == 0 {
		return nil, time.Time{}, http.StatusUnauthorized, "上传密钥无效、过期或已撤销"
	}
	user := key.User
	return &user, key.ExpiresAt.UTC(), 0, ""
}

// AgentUploadAuth resolves an upload key to its current account state.
func AgentUploadAuth(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		if user := PreAuthenticatedAgentUser(c.Request.Context()); user != nil {
			c.Set(ContextUserKey, user)
			c.Next()
			return
		}
		bearer, hasBearer := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !hasBearer {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请提供有效的 Agent 上传密钥"})
			return
		}
		user, _, _, status, errMsg := ResolveAgentKeyUser(c.Request.Context(), db, bearer)
		if status != 0 {
			c.AbortWithStatusJSON(status, gin.H{"error": errMsg})
			return
		}
		c.Set(ContextUserKey, user)
		c.Next()
	}
}
