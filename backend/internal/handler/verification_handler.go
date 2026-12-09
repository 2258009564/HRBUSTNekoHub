package handler

import (
	"errors"
	"hrbust-nekohub/internal/audit"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/verification"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	verifyAttemptWindow = 10 * time.Minute
	verifyMaxAttempts   = 5
)

type verifyAttemptLimiter struct {
	mu       sync.Mutex
	now      func() time.Time
	failures map[uint][]time.Time
}

func newVerifyAttemptLimiter(now func() time.Time) *verifyAttemptLimiter {
	if now == nil {
		now = time.Now
	}
	return &verifyAttemptLimiter{
		now:      now,
		failures: make(map[uint][]time.Time),
	}
}

func (l *verifyAttemptLimiter) allow(userID uint) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	cutoff := l.now().Add(-verifyAttemptWindow)
	recent := pruneOldTimestamps(l.failures[userID], cutoff)
	if len(recent) == 0 {
		delete(l.failures, userID)
	} else {
		l.failures[userID] = recent
	}
	return len(recent) < verifyMaxAttempts
}

func (l *verifyAttemptLimiter) recordFailure(userID uint) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	cutoff := now.Add(-verifyAttemptWindow)
	recent := pruneOldTimestamps(l.failures[userID], cutoff)
	recent = append(recent, now)
	l.failures[userID] = recent
}

func (l *verifyAttemptLimiter) reset(userID uint) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, userID)
}

func pruneOldTimestamps(list []time.Time, cutoff time.Time) []time.Time {
	if len(list) == 0 {
		return nil
	}
	idx := 0
	for idx < len(list) && !list[idx].After(cutoff) {
		idx++
	}
	if idx == len(list) {
		return nil
	}
	out := make([]time.Time, len(list)-idx)
	copy(out, list[idx:])
	return out
}

type VerificationHandler struct {
	svc     *verification.Service
	limiter *verifyAttemptLimiter
	audit   *audit.Recorder
}

func NewVerificationHandler(svc *verification.Service) *VerificationHandler {
	return &VerificationHandler{
		svc:     svc,
		limiter: newVerifyAttemptLimiter(time.Now),
	}
}

func (h *VerificationHandler) WithAudit(rec *audit.Recorder) *VerificationHandler {
	h.audit = rec
	return h
}

func (h *VerificationHandler) ListMethods(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"items": h.svc.ListMethods(),
	})
}

type sendEduCodeReq struct {
	EduEmail string `json:"edu_email" binding:"required"`
}

func (h *VerificationHandler) SendEduCode(c *gin.Context) {
	var req sendEduCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入校内邮箱地址"})
		return
	}
	user := middleware.CurrentUser(c)
	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}

	if err := h.svc.SendEduCode(c.Request.Context(), user, req.EduEmail); err != nil {
		writeVerificationError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "验证码已发送至你的校内邮箱，10 分钟内有效"})
}

type verifyCampusReq struct {
	Method   string `json:"method"`
	EduEmail string `json:"edu_email"`
	Code     string `json:"code"`
	SSOToken string `json:"sso_token"`
}

func (h *VerificationHandler) Verify(c *gin.Context) {
	var req verifyCampusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写完整的校园认证信息"})
		return
	}
	user := middleware.CurrentUser(c)
	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}

	method := strings.TrimSpace(req.Method)
	if method == "" {
		method = model.VerificationMethodEduEmail
	}

	if !h.limiter.allow(user.ID) {
		h.audit.Record(c, audit.Event{
			Category:    "auth",
			Action:      "auth.verify_edu",
			Result:      "denied",
			TargetType:  "user",
			TargetID:    user.ID,
			TargetLabel: user.Nickname,
			Reason:      "验证尝试次数过多",
		})
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "验证码错误次数过多，请 10 分钟后再试"})
		return
	}

	updated, err := h.svc.VerifySelfService(c.Request.Context(), user.ID, method, verification.VerifyPayload{
		EduEmail: req.EduEmail,
		Code:     req.Code,
		SSOToken: req.SSOToken,
	})
	if err != nil {
		if errors.Is(err, verification.ErrCodeMismatch) || errors.Is(err, verification.ErrCodeInvalidOrExpired) {
			h.limiter.recordFailure(user.ID)
		}
		h.audit.Record(c, audit.Event{
			Category:    "auth",
			Action:      "auth.verify_edu",
			Result:      "failure",
			TargetType:  "user",
			TargetID:    user.ID,
			TargetLabel: user.Nickname,
			Reason:      err.Error(),
		})
		writeVerificationError(c, err)
		return
	}

	h.limiter.reset(user.ID)
	h.audit.Record(c, audit.Event{
		Category:    "auth",
		Action:      "auth.verify_edu",
		Result:      "success",
		TargetType:  "user",
		TargetID:    user.ID,
		TargetLabel: user.Nickname,
		Detail:      map[string]any{"method": method},
	})
	c.JSON(http.StatusOK, gin.H{
		"message": "校园身份认证成功，已解锁上传权限",
		"user":    userDTO(updated),
	})
}

func writeVerificationError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, verification.ErrInvalidStudentID),
		errors.Is(err, verification.ErrInvalidEduEmail),
		errors.Is(err, verification.ErrUnknownMethod),
		errors.Is(err, verification.ErrCodeInvalidOrExpired),
		errors.Is(err, verification.ErrCodeMismatch),
		errors.Is(err, verification.ErrEmptyCode),
		errors.Is(err, verification.ErrSSOTokenMissing),
		errors.Is(err, verification.ErrSSOTokenInvalid),
		errors.Is(err, verification.ErrSSOTokenExpired):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, verification.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, verification.ErrUserBanned):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, verification.ErrAlreadyVerified),
		errors.Is(err, verification.ErrStudentIDAlreadyBound),
		errors.Is(err, verification.ErrStudentIDLockedByBanned),
		errors.Is(err, verification.ErrBannedUserLocked),
		errors.Is(err, verification.ErrSSOTokenReplayed):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, verification.ErrRateLimited):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
	case errors.Is(err, verification.ErrMailerUnavailable),
		errors.Is(err, verification.ErrProviderUnavailable),
		errors.Is(err, verification.ErrEmptyHashSalt):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
	case errors.Is(err, verification.ErrMailSendFailed):
		c.JSON(http.StatusBadGateway, gin.H{"error": "验证码邮件发送失败，请稍后重试"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "校园身份认证处理失败，请稍后重试"})
	}
}
