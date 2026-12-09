package handler

import (
	"errors"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type setOutdatedReq struct {
	IsOutdated bool   `json:"is_outdated"`
	Reason     string `json:"reason"`
}

func trimRunes(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen])
}

// setMaterialOutdatedTx updates outdated state and reconciles pending user outdated feedbacks.
func setMaterialOutdatedTx(tx *gorm.DB, mat *model.Material, actorID uint, isOutdated bool, reason string) error {
	if mat.Status == model.MaterialStatusDeleted {
		return errors.New("资料已删除，无法修改过时标签")
	}
	if mat.Status == model.MaterialStatusPending {
		return errors.New("资料尚未发布，无法修改过时标签")
	}

	now := time.Now()
	cleanReason := trimRunes(reason, 200)
	updates := map[string]any{
		"is_outdated":             isOutdated,
		"outdated_feedback_count": 0,
	}
	if isOutdated {
		updates["outdated_reason"] = cleanReason
		updates["outdated_at"] = &now
		updates["outdated_by"] = actorID
	} else {
		updates["outdated_reason"] = ""
		updates["outdated_at"] = nil
		updates["outdated_by"] = nil
	}
	if err := tx.Model(&model.Material{}).Where("id = ?", mat.ID).Updates(updates).Error; err != nil {
		return err
	}

	if tx.Migrator().HasTable(&model.MaterialOutdatedFeedback{}) {
		fbStatus := model.OutdatedFeedbackDismissed
		if isOutdated {
			fbStatus = model.OutdatedFeedbackAccepted
		}
		if err := tx.Model(&model.MaterialOutdatedFeedback{}).
			Where("material_id = ? AND status = ?", mat.ID, model.OutdatedFeedbackPending).
			Updates(map[string]any{
				"status":     fbStatus,
				"handled_by": actorID,
				"handled_at": &now,
			}).Error; err != nil {
			return err
		}
	}
	return nil
}

func (h *MaterialHandler) loadMaterialAndCheckOutdatedPerm(c *gin.Context) (*model.Material, *model.User, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的资料 ID"})
		return nil, nil, false
	}
	user := middleware.CurrentUser(c)
	var mat model.Material
	if err := h.db.First(&mat, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "资料不存在"})
			return nil, nil, false
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询资料失败"})
		return nil, nil, false
	}
	if mat.UploaderID != user.ID && user.Role != model.RoleAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "仅上传者本人或管理员可操作"})
		return nil, nil, false
	}
	return &mat, user, true
}

// SetOutdated lets a material uploader or admin mark/unmark a material as outdated while preserving preview & download.
func (h *MaterialHandler) SetOutdated(c *gin.Context) {
	var req setOutdatedReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
		return
	}

	mat, user, ok := h.loadMaterialAndCheckOutdatedPerm(c)
	if !ok {
		return
	}

	if err := h.db.Transaction(func(tx *gorm.DB) error {
		return setMaterialOutdatedTx(tx, mat, user.ID, req.IsOutdated, req.Reason)
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_ = h.db.Preload("Major").Preload("Uploader").Preload("Uploader.Major").First(mat, mat.ID).Error
	dto := h.hydrateMaterials(c, []model.Material{*mat})
	msg := "已标为过时（保留预览与下载）"
	if !req.IsOutdated {
		msg = "已取消过时标签"
	}
	c.JSON(http.StatusOK, gin.H{"message": msg, "item": dto[0]})
}

type outdatedFeedbackReq struct {
	Reason string `json:"reason"`
}

// SubmitOutdatedFeedback allows registered non-banned users to report a material as outdated.
func (h *MaterialHandler) SubmitOutdatedFeedback(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的资料 ID"})
		return
	}
	var req outdatedFeedbackReq
	_ = c.ShouldBindJSON(&req)
	reason := trimRunes(req.Reason, 200)

	var mat model.Material
	if err := h.db.Where("id = ? AND status = ?", id, model.MaterialStatusActive).First(&mat).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "资料不存在或暂不可见"})
		return
	}

	user := middleware.CurrentUser(c)
	if mat.UploaderID == user.ID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "你可以直接为自己上传的资料设置过时标签"})
		return
	}
	if mat.IsOutdated {
		c.JSON(http.StatusConflict, gin.H{"error": "该资料已被标记为过时"})
		return
	}

	var pendingCount int64
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		var existing model.MaterialOutdatedFeedback
		err := tx.Where("material_id = ? AND user_id = ?", mat.ID, user.ID).First(&existing).Error
		switch {
		case err == nil:
			if err := tx.Model(&existing).Updates(map[string]any{
				"reason":     reason,
				"status":     model.OutdatedFeedbackPending,
				"handled_by": nil,
				"handled_at": nil,
			}).Error; err != nil {
				return err
			}
		case errors.Is(err, gorm.ErrRecordNotFound):
			fb := model.MaterialOutdatedFeedback{
				MaterialID: mat.ID,
				UserID:     user.ID,
				Reason:     reason,
				Status:     model.OutdatedFeedbackPending,
			}
			if err := tx.Create(&fb).Error; err != nil {
				return err
			}
		default:
			return err
		}
		if err := tx.Model(&model.MaterialOutdatedFeedback{}).
			Where("material_id = ? AND status = ?", mat.ID, model.OutdatedFeedbackPending).
			Count(&pendingCount).Error; err != nil {
			return err
		}
		return tx.Model(&model.Material{}).Where("id = ?", mat.ID).
			Update("outdated_feedback_count", pendingCount).Error
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交过时反馈失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":                 "已提交过时反馈，上传者与管理员将收到提示",
		"outdated_feedback_count": pendingCount,
	})
}

// ListOutdatedFeedbacks returns pending/historical outdated feedbacks on a material for its uploader or admins.
func (h *MaterialHandler) ListOutdatedFeedbacks(c *gin.Context) {
	mat, _, ok := h.loadMaterialAndCheckOutdatedPerm(c)
	if !ok {
		return
	}

	var rows []model.MaterialOutdatedFeedback
	if err := h.db.Preload("User").
		Where("material_id = ?", mat.ID).
		Order("CASE WHEN status = 'pending' THEN 0 ELSE 1 END, updated_at DESC").
		Limit(50).
		Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取过时反馈失败"})
		return
	}

	items := make([]gin.H, 0, len(rows))
	for i := range rows {
		r := rows[i]
		items = append(items, gin.H{
			"id":              r.ID,
			"material_id":     r.MaterialID,
			"user_id":         r.UserID,
			"user_nickname":   r.User.Nickname,
			"user_avatar_url": r.User.AvatarURL(),
			"user_badge":      r.User.BadgeLabel(),
			"user_badge_kind": r.User.BadgeKind(),
			"user_role":       r.User.Role,
			"reason":          r.Reason,
			"status":          r.Status,
			"created_at":      r.CreatedAt,
			"updated_at":      r.UpdatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

// DismissOutdatedFeedbacks lets the uploader or admin dismiss pending outdated feedbacks on a material.
func (h *MaterialHandler) DismissOutdatedFeedbacks(c *gin.Context) {
	mat, user, ok := h.loadMaterialAndCheckOutdatedPerm(c)
	if !ok {
		return
	}
	now := time.Now()
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.MaterialOutdatedFeedback{}).
			Where("material_id = ? AND status = ?", mat.ID, model.OutdatedFeedbackPending).
			Updates(map[string]any{
				"status":     model.OutdatedFeedbackDismissed,
				"handled_by": user.ID,
				"handled_at": &now,
			}).Error; err != nil {
			return err
		}
		return tx.Model(&model.Material{}).Where("id = ?", mat.ID).Update("outdated_feedback_count", 0).Error
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "忽略过时反馈失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已忽略待处理过时反馈"})
}
