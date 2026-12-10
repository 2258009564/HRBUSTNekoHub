package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"hrbust-nekohub/internal/model"

	"github.com/gin-gonic/gin"
)

// auditLogRow is the API shape of one audit record: the stored row plus a
// read-time IP location so historical rows benefit without a schema change.
type auditLogRow struct {
	model.AuditLog
	IPLocation string `json:"ip_location,omitempty"`
}

// decorateAuditRows attaches the reverse-geocoded location to each row. The
// lookup is cached and time-boxed, so a slow or unreachable provider only
// leaves ip_location empty.
func (h *AdminHandler) decorateAuditRows(ctx context.Context, rows []model.AuditLog) []auditLogRow {
	out := make([]auditLogRow, len(rows))
	if h.ipGeo == nil || !h.ipGeo.Enabled() {
		for i := range rows {
			out[i] = auditLogRow{AuditLog: rows[i]}
		}
		return out
	}
	ips := make([]string, 0, len(rows))
	for i := range rows {
		ips = append(ips, rows[i].IP)
	}
	lookupCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	locations := h.ipGeo.LookupMany(lookupCtx, ips)
	for i := range rows {
		out[i] = auditLogRow{AuditLog: rows[i]}
		if loc, ok := locations[rows[i].IP]; ok {
			out[i].IPLocation = loc.Display
		}
	}
	return out
}

// ListAuditLogs returns the admin audit trail with category/action/result,
// actor, target and date-range filters.
func (h *AdminHandler) ListAuditLogs(c *gin.Context) {
	if !h.db.Migrator().HasTable(&model.AuditLog{}) {
		c.JSON(http.StatusOK, gin.H{"items": []model.AuditLog{}, "total": 0, "page": 1, "page_size": 20})
		return
	}
	params := parseListParams(c, map[string]string{"created_at": "created_at"}, "created_at")
	query := h.db.Model(&model.AuditLog{})

	if v := strings.TrimSpace(c.Query("category")); v != "" && v != "all" {
		query = query.Where("category = ?", v)
	}
	if v := strings.TrimSpace(c.Query("action")); v != "" && v != "all" {
		query = query.Where("action = ?", v)
	}
	if v := strings.TrimSpace(c.Query("result")); v != "" && v != "all" {
		query = query.Where("result = ?", v)
	}
	if v := strings.TrimSpace(c.Query("actor_id")); v != "" {
		id, err := strconv.ParseUint(v, 10, 64)
		if err != nil || id == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的操作人 ID"})
			return
		}
		query = query.Where("actor_id = ?", id)
	}
	if v := strings.TrimSpace(c.Query("target_type")); v != "" && v != "all" {
		query = query.Where("target_type = ?", v)
	}
	if v := strings.TrimSpace(c.Query("target_id")); v != "" {
		id, err := strconv.ParseUint(v, 10, 64)
		if err != nil || id == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的目标 ID"})
			return
		}
		query = query.Where("target_id = ?", id)
	}
	if from := strings.TrimSpace(c.Query("from")); from != "" {
		ts, err := parseAuditTime(from, false)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "from 时间格式无效，请使用 YYYY-MM-DD 或 RFC3339"})
			return
		}
		query = query.Where("created_at >= ?", ts)
	}
	if to := strings.TrimSpace(c.Query("to")); to != "" {
		ts, err := parseAuditTime(to, true)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "to 时间格式无效，请使用 YYYY-MM-DD 或 RFC3339"})
			return
		}
		query = query.Where("created_at <= ?", ts)
	}
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		like := "%" + escapeLike(q) + "%"
		query = query.Where("(LOWER(action) LIKE LOWER(?) OR LOWER(reason) LIKE LOWER(?) OR LOWER(target_label) LIKE LOWER(?) OR LOWER(actor_name) LIKE LOWER(?))", like, like, like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		serverError(c, err)
		return
	}
	rows := make([]model.AuditLog, 0, params.PageSize)
	if err := query.Order(params.Sort + " " + params.Order + ", id DESC").
		Offset((params.Page - 1) * params.PageSize).
		Limit(params.PageSize).
		Find(&rows).Error; err != nil {
		serverError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     h.decorateAuditRows(c.Request.Context(), rows),
		"total":     total,
		"page":      params.Page,
		"page_size": params.PageSize,
	})
}

// AuditStats aggregates the last 7 days by category/result plus the most
// frequent actions for filter dropdowns and the dashboard.
func (h *AdminHandler) AuditStats(c *gin.Context) {
	if !h.db.Migrator().HasTable(&model.AuditLog{}) {
		c.JSON(http.StatusOK, gin.H{"by_category": []gin.H{}, "by_result": []gin.H{}, "by_action": []gin.H{}})
		return
	}
	since := time.Now().AddDate(0, 0, -7)

	type countRow struct {
		Key   string
		Count int64
	}
	group := func(column string, limit int) []gin.H {
		var rows []countRow
		q := h.db.Model(&model.AuditLog{}).
			Select(column+" AS key, COUNT(*) AS count").
			Where("created_at >= ?", since).
			Group(column).
			Order("count DESC")
		if limit > 0 {
			q = q.Limit(limit)
		}
		_ = q.Scan(&rows).Error
		out := make([]gin.H, 0, len(rows))
		for _, r := range rows {
			out = append(out, gin.H{"key": r.Key, "count": r.Count})
		}
		return out
	}

	c.JSON(http.StatusOK, gin.H{
		"by_category": group("category", 0),
		"by_result":   group("result", 0),
		"by_action":   group("action", 20),
	})
}

func parseAuditTime(raw string, endOfDay bool) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if ts, err := time.Parse(time.RFC3339, raw); err == nil {
		return ts, nil
	}
	ts, err := time.ParseInLocation("2006-01-02", raw, time.Local)
	if err != nil {
		return time.Time{}, err
	}
	if endOfDay {
		ts = ts.Add(24*time.Hour - time.Nanosecond)
	}
	return ts, nil
}
