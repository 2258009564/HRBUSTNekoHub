package middleware

import (
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/pkg/jwtutil"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const ContextUserKey = "currentUser"

// AuthRequired validates the Bearer JWT and loads the fresh User from DB.
// Optional max-age arguments enforce shorter token lifetimes for regular users
// and admins without invalidating tokens issued before this deploy.
func AuthRequired(db *gorm.DB, jwtSecret string, maxAges ...time.Duration) gin.HandlerFunc {
	userMaxAge, adminMaxAge := pickMaxAges(maxAges)
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
			return
		}
		tokenStr := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		claims, err := jwtutil.Parse(jwtSecret, tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "登录已失效，请重新登录"})
			return
		}
		if tokenTooOld(claims, userMaxAge, adminMaxAge) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "登录已过期，请重新登录"})
			return
		}

		var user model.User
		if err := db.Preload("Major").First(&user, claims.UserID).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "账号不存在"})
			return
		}
		if passwordChangedAfter(claims, &user) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "密码已更新，请重新登录"})
			return
		}
		c.Set(ContextUserKey, &user)
		c.Next()
	}
}

// OptionalAuth parses a Bearer JWT if present and sets currentUser without aborting guests.
func OptionalAuth(db *gorm.DB, jwtSecret string, maxAges ...time.Duration) gin.HandlerFunc {
	userMaxAge, adminMaxAge := pickMaxAges(maxAges)
	return func(c *gin.Context) {
		if u := PreAuthenticatedAgentUser(c.Request.Context()); u != nil {
			c.Set(ContextUserKey, u)
			c.Next()
			return
		}
		header := c.GetHeader("Authorization")
		if strings.HasPrefix(header, "Bearer ") && db != nil {
			tokenStr := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
			if claims, err := jwtutil.Parse(jwtSecret, tokenStr); err == nil && !tokenTooOld(claims, userMaxAge, adminMaxAge) {
				var user model.User
				if err := db.Preload("Major").First(&user, claims.UserID).Error; err == nil && !passwordChangedAfter(claims, &user) {
					c.Set(ContextUserKey, &user)
				}
			}
		}
		c.Next()
	}
}

func pickMaxAges(maxAges []time.Duration) (time.Duration, time.Duration) {
	var userMaxAge, adminMaxAge time.Duration
	if len(maxAges) > 0 {
		userMaxAge = maxAges[0]
	}
	if len(maxAges) > 1 {
		adminMaxAge = maxAges[1]
	}
	return userMaxAge, adminMaxAge
}

func tokenTooOld(claims *jwtutil.Claims, userMaxAge, adminMaxAge time.Duration) bool {
	if claims == nil || claims.IssuedAt == nil {
		return false
	}
	maxAge := userMaxAge
	if claims.Role == model.RoleAdmin && adminMaxAge > 0 {
		maxAge = adminMaxAge
	}
	if maxAge <= 0 {
		return false
	}
	return time.Since(claims.IssuedAt.Time) > maxAge
}

func passwordChangedAfter(claims *jwtutil.Claims, user *model.User) bool {
	if claims == nil || claims.IssuedAt == nil || user == nil || user.PasswordChangedAt == nil {
		return false
	}
	return claims.IssuedAt.Time.Unix() < user.PasswordChangedAt.Unix()
}

// NotBanned ensures the authenticated user is not banned (required for commenting/social actions).
func NotBanned() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := CurrentUser(c)
		if user == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
			return
		}
		if user.IsBanned {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "你的账号已被禁言，暂时无法发表评论"})
			return
		}
		c.Next()
	}
}

// VerifiedAndNotBanned ensures the authenticated user is verified and not banned (required for uploads).
func VerifiedAndNotBanned() gin.HandlerFunc {
	return requireVerifiedAndNotBanned(
		"你的账号已被禁言，无法上传资料或新增分类，但仍可正常下载",
		"上传资料需要先完成校园身份认证，请前往个人中心完成认证后再试",
	)
}

// VerifiedAndNotBannedComment ensures the authenticated user is verified and not banned before posting comments.
func VerifiedAndNotBannedComment() gin.HandlerFunc {
	return requireVerifiedAndNotBanned(
		"你的账号已被禁言，暂时无法发表评论",
		"发表评论需要先完成校园身份认证，请前往个人中心完成认证后再试",
	)
}

func requireVerifiedAndNotBanned(bannedMsg, unverifiedMsg string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := CurrentUser(c)
		if user == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
			return
		}
		if user.IsBanned {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": bannedMsg})
			return
		}
		if !user.IsVerified {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": unverifiedMsg})
			return
		}
		c.Next()
	}
}

// AdminRequired ensures the authenticated user has admin role.
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := CurrentUser(c)
		if user == nil || user.Role != model.RoleAdmin {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "需要管理员权限"})
			return
		}
		c.Next()
	}
}

func CurrentUser(c *gin.Context) *model.User {
	val, ok := c.Get(ContextUserKey)
	if !ok {
		return nil
	}
	user, _ := val.(*model.User)
	return user
}
