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

type AppealHandler struct {
	db *gorm.DB
}

func NewAppealHandler(db *gorm.DB) *AppealHandler {
	return &AppealHandler{db: db}
}

func (h *AppealHandler) isReportOwner(rep *model.Report, userID uint) bool {
	if rep.TargetAuthorID == userID {
		return true
	}
	effTarget := rep.TargetType
	if effTarget == "" {
		effTarget = model.ReportTargetMaterial
	}
	if effTarget == model.ReportTargetComment && rep.CommentID != nil {
		var c model.Comment
		if err := h.db.Select("user_id").First(&c, *rep.CommentID).Error; err == nil {
			return c.UserID == userID
		}
		return false
	}
	if effTarget == model.ReportTargetDynamic && rep.DynamicID != nil {
		var d model.DynamicPost
		if err := h.db.Select("user_id").First(&d, *rep.DynamicID).Error; err == nil {
			return d.UserID == userID
		}
		return false
	}
	var m model.Material
	if err := h.db.Select("uploader_id").First(&m, rep.MaterialID).Error; err == nil {
		return m.UploaderID == userID
	}
	return false
}

func toMyReportDTO(r *model.Report) gin.H {
	effTarget := r.TargetType
	if effTarget == "" {
		effTarget = model.ReportTargetMaterial
	}
	matTitle := r.Material.Title
	if matTitle == "" {
		matTitle = r.TargetTitle
	}
	matCourse := r.Material.CourseName
	if matCourse == "" && effTarget == model.ReportTargetMaterial {
		matCourse = r.TargetSnippet
	}
	var commentContent, commentStatus string
	if r.Comment != nil {
		commentContent = r.Comment.Content
		commentStatus = r.Comment.Status
	} else if effTarget == model.ReportTargetComment {
		commentContent = r.TargetSnippet
	}
	var dynamicContent, dynamicStatus string
	if r.Dynamic != nil {
		dynamicContent = r.Dynamic.Content
		dynamicStatus = r.Dynamic.Status
	} else if effTarget == model.ReportTargetDynamic {
		dynamicContent = r.TargetSnippet
	}
	canAppeal := r.Status != model.ReportStatusDismissed &&
		r.AppealStatus != model.AppealStatusApproved &&
		r.AppealStatus != model.AppealStatusRejected

	return gin.H{
		"id":              r.ID,
		"target_type":     effTarget,
		"material_id":     r.MaterialID,
		"material_title":  matTitle,
		"material_course": matCourse,
		"material_major":  r.Material.Major.Name,
		"material_status": r.Material.Status,
		"comment_id":      r.CommentID,
		"comment_content": commentContent,
		"comment_status":  commentStatus,
		"dynamic_id":      r.DynamicID,
		"dynamic_content": dynamicContent,
		"dynamic_status":  dynamicStatus,
		"reason_type":     r.ReasonType,
		"detail":          r.Detail,
		"status":          r.Status,
		"admin_note":      r.AdminNote,
		"handled_at":      r.HandledAt,
		"created_at":      r.CreatedAt,
		"appeal_status":   r.AppealStatus,
		"appeal_tag":      r.AppealTag,
		"appeal_detail":   r.AppealDetail,
		"appealed_at":     r.AppealedAt,
		"appeal_note":     r.AppealNote,
		"can_appeal":      canAppeal,
	}
}

func (h *AppealHandler) ListMyReports(c *gin.Context) {
	user := middleware.CurrentUser(c)
	targetType := strings.TrimSpace(c.Query("target_type"))
	status := strings.TrimSpace(c.Query("status"))

	query := h.db.Model(&model.Report{}).
		Preload("Material").Preload("Material.Major").
		Preload("Comment").
		Preload("Dynamic").
		Where(
			`(target_author_id = ? OR ((target_type = 'material' OR target_type = '') AND EXISTS (SELECT 1 FROM materials m WHERE m.id = reports.material_id AND m.uploader_id = ?)) OR (target_type = 'comment' AND EXISTS (SELECT 1 FROM comments c WHERE c.id = reports.comment_id AND c.user_id = ?)))`,
			user.ID, user.ID, user.ID,
		)

	switch targetType {
	case model.ReportTargetMaterial:
		query = query.Where("(target_type = ? OR target_type = '')", model.ReportTargetMaterial)
	case model.ReportTargetComment:
		query = query.Where("target_type = ?", model.ReportTargetComment)
	case model.ReportTargetDynamic:
		query = query.Where("target_type = ?", model.ReportTargetDynamic)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var rows []model.Report
	if err := query.Order("CASE WHEN appeal_status = 'pending' THEN 0 WHEN status = 'pending' THEN 1 ELSE 2 END, created_at DESC").
		Limit(200).
		Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取被举报记录失败"})
		return
	}

	items := make([]gin.H, 0, len(rows))
	for i := range rows {
		items = append(items, toMyReportDTO(&rows[i]))
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

type submitAppealReq struct {
	AppealTag    string `json:"appeal_tag" binding:"required"`
	AppealDetail string `json:"appeal_detail" binding:"required"`
}

func (h *AppealHandler) SubmitAppeal(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的举报 ID"})
		return
	}
	var req submitAppealReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择申诉标签并填写申诉内容"})
		return
	}

	tag := strings.TrimSpace(req.AppealTag)
	detail := strings.TrimSpace(req.AppealDetail)
	if len([]rune(tag)) < 2 || len([]rune(tag)) > 32 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "申诉标签长度需在 2 到 32 个字符之间"})
		return
	}
	if len([]rune(detail)) < 5 || len([]rune(detail)) > 1000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "申诉说明长度需在 5 到 1000 个字符之间"})
		return
	}

	var rep model.Report
	if err := h.db.Preload("Material").Preload("Material.Major").Preload("Comment").Preload("Dynamic").First(&rep, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "举报记录不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询举报记录失败"})
		return
	}

	user := middleware.CurrentUser(c)
	if !h.isReportOwner(&rep, user.ID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "只能对本人被举报的文件或评论发起申诉"})
		return
	}
	if rep.Status == model.ReportStatusDismissed {
		c.JSON(http.StatusConflict, gin.H{"error": "该举报已被驳回，无需申诉"})
		return
	}
	if rep.AppealStatus == model.AppealStatusApproved || rep.AppealStatus == model.AppealStatusRejected {
		c.JSON(http.StatusConflict, gin.H{"error": "该申诉已审核完毕，无法重复修改"})
		return
	}

	now := time.Now()
	if err := h.db.Model(&rep).Updates(map[string]any{
		"appeal_status": model.AppealStatusPending,
		"appeal_tag":    tag,
		"appeal_detail": detail,
		"appealed_at":   &now,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交申诉失败"})
		return
	}
	rep.AppealStatus = model.AppealStatusPending
	rep.AppealTag = tag
	rep.AppealDetail = detail
	rep.AppealedAt = &now

	c.JSON(http.StatusOK, gin.H{
		"message": "申诉已提交，管理员处理时会一并核查你的申诉内容",
		"item":    toMyReportDTO(&rep),
	})
}
