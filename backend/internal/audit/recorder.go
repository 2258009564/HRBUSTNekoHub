package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/pkg/clientip"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	ctxDetailKey   = "auditDetail"
	ctxReasonKey   = "auditReason"
	ctxTargetKey   = "auditTarget"
	userContextKey = "currentUser"
	requestIDKey   = "requestID"
	maxDetailBytes = 2048
)

// Target lets a handler enrich the target snapshot used by the admin audit
// middleware (for example the material title at deletion time).
type Target struct {
	Type  string
	ID    uint
	Label string
}

// Event describes one auditable action.
type Event struct {
	Category    string
	Action      string
	Result      string // success | failure | denied
	TargetType  string
	TargetID    uint
	TargetLabel string
	Reason      string
	Detail      any
}

// Recorder writes audit rows on a best-effort basis: a failed insert is logged
// but never breaks the business request.
type Recorder struct {
	db     *gorm.DB
	logger *slog.Logger
}

func New(db *gorm.DB, logger *slog.Logger) *Recorder {
	return &Recorder{db: db, logger: logger}
}

func (r *Recorder) Record(c *gin.Context, e Event) {
	if r == nil || r.db == nil || c == nil {
		return
	}
	if e.Category == "" {
		e.Category = "system"
	}
	if e.Result == "" {
		e.Result = "success"
	}
	if e.Reason == "" {
		e.Reason = c.GetString(ctxReasonKey)
	}
	detail := e.Detail
	if detail == nil {
		if v, ok := c.Get(ctxDetailKey); ok {
			detail = v
		}
	}

	row := model.AuditLog{
		Category:    truncate(e.Category, 24),
		Action:      truncate(e.Action, 64),
		Result:      truncate(e.Result, 16),
		TargetType:  truncate(e.TargetType, 32),
		TargetID:    e.TargetID,
		TargetLabel: truncate(e.TargetLabel, 255),
		Reason:      truncate(e.Reason, 512),
		Detail:      encodeDetail(detail),
		IP:          truncate(clientip.From(c), 64),
		UserAgent:   truncate(c.GetHeader("User-Agent"), 255),
		RequestID:   truncate(c.GetString(requestIDKey), 64),
		CreatedAt:   time.Now(),
	}
	if user, ok := c.Get(userContextKey); ok {
		if u, ok := user.(*model.User); ok && u != nil {
			id := u.ID
			row.ActorID = &id
			row.ActorName = truncate(u.Nickname, 64)
			row.ActorRole = truncate(u.Role, 16)
		}
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 2*time.Second)
	defer cancel()
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil && r.logger != nil {
		r.logger.Error("audit write failed", "action", row.Action, "error", err)
	}
}

// SetDetail attaches extra JSON context for the audit row written by a
// middleware or handler in the same request.
func SetDetail(c *gin.Context, detail any) {
	if c != nil {
		c.Set(ctxDetailKey, detail)
	}
}

// SetReason attaches a human-readable reason for the audit row.
func SetReason(c *gin.Context, reason string) {
	if c != nil {
		c.Set(ctxReasonKey, reason)
	}
}

// SetTarget attaches a typed target snapshot for the audit middleware.
func SetTarget(c *gin.Context, targetType string, id uint, label string) {
	if c != nil {
		c.Set(ctxTargetKey, Target{Type: targetType, ID: id, Label: label})
	}
}

// TargetFromContext returns the target snapshot set earlier in the request.
func TargetFromContext(c *gin.Context) (Target, bool) {
	if c == nil {
		return Target{}, false
	}
	v, ok := c.Get(ctxTargetKey)
	if !ok {
		return Target{}, false
	}
	t, ok := v.(Target)
	return t, ok
}

// MergeDetail merges base fields with any detail set earlier in the request.
func MergeDetail(c *gin.Context, base map[string]any) map[string]any {
	if c == nil {
		return base
	}
	v, ok := c.Get(ctxDetailKey)
	if !ok {
		return base
	}
	switch extra := v.(type) {
	case map[string]any:
		for k, val := range extra {
			base[k] = val
		}
	case gin.H:
		for k, val := range extra {
			base[k] = val
		}
	}
	return base
}

// MaskEmail keeps the first character and domain, e.g. a***@qq.com.
func MaskEmail(email string) string {
	email = strings.TrimSpace(email)
	at := strings.LastIndex(email, "@")
	if at <= 0 {
		if len(email) <= 2 {
			return "***"
		}
		return email[:1] + "***"
	}
	local, domain := email[:at], email[at+1:]
	if local == "" {
		return "***@" + domain
	}
	return local[:1] + "***@" + domain
}

func encodeDetail(detail any) string {
	if detail == nil {
		return ""
	}
	var raw string
	if s, ok := detail.(string); ok {
		raw = s
	} else if b, err := json.Marshal(detail); err == nil {
		raw = string(b)
	} else {
		raw = fmt.Sprintf("%v", detail)
	}
	return truncate(raw, maxDetailBytes)
}

func truncate(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	// Trim at a valid UTF-8 boundary to avoid broken JSON/text columns.
	for max > 0 && (s[max]&0xC0) == 0x80 {
		max--
	}
	return s[:max]
}
