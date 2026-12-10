package handler

import (
	"errors"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/moderation"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func hideTargetTx(tx *gorm.DB, targetType string, targetID uint, adminID uint, adminName, source, reason string) (bool, error) {
	switch targetType {
	case model.ModerationTargetMaterial:
		var mat model.Material
		if err := tx.First(&mat, targetID).Error; err != nil {
			return false, err
		}
		return moderation.HideMaterialTx(tx, &mat, adminID, adminName, source, reason)
	case model.ModerationTargetComment:
		var cmt model.Comment
		if err := tx.First(&cmt, targetID).Error; err != nil {
			return false, err
		}
		return moderation.ManualHideCommentTx(tx, &cmt, adminID, adminName, source, reason)
	case model.ModerationTargetDynamic:
		var dyn model.DynamicPost
		if err := tx.First(&dyn, targetID).Error; err != nil {
			return false, err
		}
		return moderation.HideDynamicTx(tx, &dyn, adminID, adminName, source, reason)
	case model.ModerationTargetDynamicComment:
		var dc model.DynamicComment
		if err := tx.First(&dc, targetID).Error; err != nil {
			return false, err
		}
		return moderation.HideDynamicCommentTx(tx, &dc, &adminID, adminName, source, reason)
	case model.ModerationTargetCollection:
		var col model.Collection
		if err := tx.First(&col, targetID).Error; err != nil {
			return false, err
		}
		return moderation.HideCollectionTx(tx, &col, adminID, adminName, source, reason)
	default:
		return false, errors.New("不支持的内容类型")
	}
}

func restoreTargetTx(tx *gorm.DB, targetType string, targetID uint, adminID uint, adminName, reason string, grantImmune bool) (bool, error) {
	switch targetType {
	case model.ModerationTargetMaterial:
		var mat model.Material
		if err := tx.First(&mat, targetID).Error; err != nil {
			return false, err
		}
		return moderation.RestoreMaterialTx(tx, &mat, adminID, adminName, reason)
	case model.ModerationTargetComment:
		var cmt model.Comment
		if err := tx.First(&cmt, targetID).Error; err != nil {
			return false, err
		}
		var mat model.Material
		if err := tx.Select("id, status").First(&mat, cmt.MaterialID).Error; err == nil && mat.Status != model.MaterialStatusActive {
			return false, errors.New("所属资料当前非公开状态，请先恢复或检查所属资料")
		}
		restored, err := moderation.RestoreCommentTx(tx, &cmt, &adminID, adminName, reason, grantImmune)
		if err != nil {
			return false, err
		}
		if restored {
			now := time.Now()
			_ = tx.Model(&model.Report{}).
				Where("target_type = ? AND comment_id = ? AND status = ?", model.ReportTargetComment, cmt.ID, model.ReportStatusPending).
				Updates(map[string]any{
					"status":     model.ReportStatusDismissed,
					"handled_by": adminID,
					"handled_at": &now,
					"admin_note": reason,
				}).Error
		}
		return restored, nil
	case model.ModerationTargetDynamic:
		var dyn model.DynamicPost
		if err := tx.First(&dyn, targetID).Error; err != nil {
			return false, err
		}
		return moderation.RestoreDynamicTx(tx, &dyn, adminID, adminName, reason)
	case model.ModerationTargetDynamicComment:
		var dc model.DynamicComment
		if err := tx.First(&dc, targetID).Error; err != nil {
			return false, err
		}
		var dyn model.DynamicPost
		if err := tx.Select("id, status").First(&dyn, dc.DynamicID).Error; err == nil && dyn.Status != model.DynamicStatusActive {
			return false, errors.New("所属动态当前非公开状态，请先恢复所属动态")
		}
		return moderation.RestoreDynamicCommentTx(tx, &dc, adminID, adminName, reason, grantImmune)
	case model.ModerationTargetCollection:
		var col model.Collection
		if err := tx.First(&col, targetID).Error; err != nil {
			return false, err
		}
		return moderation.RestoreCollectionTx(tx, &col, adminID, adminName, reason)
	default:
		return false, errors.New("不支持的内容类型")
	}
}

// SetMaterialOutdated lets an admin mark or unmark a material as outdated.
func (h *AdminHandler) SetMaterialOutdated(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的资料 ID"})
		return
	}
	var req setOutdatedReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}
	var mat model.Material
	if err := h.db.First(&mat, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "资料不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询资料失败"})
		return
	}
	admin := middleware.CurrentUser(c)
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		return setMaterialOutdatedTx(tx, &mat, admin.ID, req.IsOutdated, req.Reason)
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	msg := "已标记资料为过时"
	if !req.IsOutdated {
		msg = "已取消过时标签"
	}
	c.JSON(http.StatusOK, gin.H{"message": msg, "is_outdated": req.IsOutdated})
}

type batchOutdatedReq struct {
	IDs        []uint `json:"ids" binding:"required,min=1"`
	IsOutdated bool   `json:"is_outdated"`
	Reason     string `json:"reason"`
}

// BatchSetMaterialsOutdated marks or unmarks multiple materials as outdated.
func (h *AdminHandler) BatchSetMaterialsOutdated(c *gin.Context) {
	var req batchOutdatedReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供要操作的资料 ID 列表"})
		return
	}
	admin := middleware.CurrentUser(c)
	succeeded := make([]uint, 0, len(req.IDs))
	failed := make([]gin.H, 0)
	for _, id := range req.IDs {
		var mat model.Material
		if err := h.db.First(&mat, id).Error; err != nil {
			msg := "查询失败"
			if errors.Is(err, gorm.ErrRecordNotFound) {
				msg = "资料不存在"
			}
			failed = append(failed, gin.H{"id": id, "error": msg})
			continue
		}
		if err := h.db.Transaction(func(tx *gorm.DB) error {
			return setMaterialOutdatedTx(tx, &mat, admin.ID, req.IsOutdated, req.Reason)
		}); err != nil {
			failed = append(failed, gin.H{"id": id, "error": err.Error()})
			continue
		}
		succeeded = append(succeeded, id)
	}
	c.JSON(http.StatusOK, gin.H{
		"succeeded": succeeded,
		"failed":    failed,
		"total":     len(req.IDs),
	})
}

type hiddenContentDTO struct {
	TargetType      string     `json:"target_type"`
	TargetID        uint       `json:"target_id"`
	Title           string     `json:"title"`
	Snippet         string     `json:"snippet"`
	ParentTitle     string     `json:"parent_title,omitempty"`
	AuthorID        uint       `json:"author_id"`
	AuthorNickname  string     `json:"author_nickname"`
	AuthorBadge     string     `json:"author_badge"`
	AuthorBadgeKind string     `json:"author_badge_kind"`
	AuthorRole      string     `json:"author_role,omitempty"`
	Source          string     `json:"source"`
	Reason          string     `json:"reason"`
	HiddenAt        *time.Time `json:"hidden_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

func (h *AdminHandler) ListHiddenContents(c *gin.Context) {
	targetType := strings.TrimSpace(c.Query("target_type"))
	sourceFilter := strings.TrimSpace(c.Query("source"))
	q := strings.ToLower(strings.TrimSpace(c.Query("q")))
	params := parseListParams(c, map[string]string{
		"hidden_at":  "hidden_at",
		"created_at": "created_at",
	}, "hidden_at")

	includeType := func(t string) bool {
		return targetType == "" || targetType == "all" || targetType == t
	}

	counts := map[string]int64{
		model.ModerationTargetMaterial:       0,
		model.ModerationTargetComment:        0,
		model.ModerationTargetDynamic:        0,
		model.ModerationTargetDynamicComment: 0,
		model.ModerationTargetCollection:     0,
	}

	var all []hiddenContentDTO
	matchesFilter := func(dto hiddenContentDTO) bool {
		if sourceFilter != "" && dto.Source != sourceFilter {
			return false
		}
		if q != "" {
			hay := strings.ToLower(dto.Title + "\n" + dto.Snippet + "\n" + dto.ParentTitle + "\n" + dto.AuthorNickname + "\n" + dto.Reason)
			if !strings.Contains(hay, q) {
				return false
			}
		}
		return true
	}

	// 1. Materials
	if h.db.Migrator().HasTable(&model.Material{}) {
		var mats []model.Material
		_ = h.db.Preload("Uploader").Preload("Major").Where("status = ?", model.MaterialStatusHidden).Find(&mats).Error
		counts[model.ModerationTargetMaterial] = int64(len(mats))
		if includeType(model.ModerationTargetMaterial) {
			for i := range mats {
				m := mats[i]
				src := model.ModerationSourceAdminManual
				dto := hiddenContentDTO{
					TargetType:      model.ModerationTargetMaterial,
					TargetID:        m.ID,
					Title:           m.Title,
					Snippet:         m.FileName,
					ParentTitle:     m.Major.Name + " · " + m.CourseName,
					AuthorID:        m.UploaderID,
					AuthorNickname:  m.Uploader.Nickname,
					AuthorBadge:     m.Uploader.BadgeLabel(),
					AuthorBadgeKind: m.Uploader.BadgeKind(),
					AuthorRole:      m.Uploader.Role,
					Source:          src,
					Reason:          m.HiddenReason,
					HiddenAt:        m.HiddenAt,
					CreatedAt:       m.CreatedAt,
				}
				if matchesFilter(dto) {
					all = append(all, dto)
				}
			}
		}
	}

	// 2. Material comments
	if h.db.Migrator().HasTable(&model.Comment{}) {
		var cmts []model.Comment
		_ = h.db.Preload("User").Preload("Material").Where("status = ?", model.CommentStatusHidden).Find(&cmts).Error
		counts[model.ModerationTargetComment] = int64(len(cmts))
		if includeType(model.ModerationTargetComment) {
			for i := range cmts {
				r := cmts[i]
				src := r.ModerationSource
				if src == "" {
					src = model.ModerationSourceAutoAPI
				}
				dto := hiddenContentDTO{
					TargetType:      model.ModerationTargetComment,
					TargetID:        r.ID,
					Title:           "资料评论",
					Snippet:         r.Content,
					ParentTitle:     r.Material.Title,
					AuthorID:        r.UserID,
					AuthorNickname:  r.User.Nickname,
					AuthorBadge:     r.User.BadgeLabel(),
					AuthorBadgeKind: r.User.BadgeKind(),
					AuthorRole:      r.User.Role,
					Source:          src,
					Reason:          r.ModerationReason,
					HiddenAt:        r.AutoHiddenAt,
					CreatedAt:       r.CreatedAt,
				}
				if matchesFilter(dto) {
					all = append(all, dto)
				}
			}
		}
	}

	// 3. Dynamics
	if h.db.Migrator().HasTable(&model.DynamicPost{}) {
		var dyns []model.DynamicPost
		_ = h.db.Preload("User").Preload("Major").Where("status = ?", model.DynamicStatusHidden).Find(&dyns).Error
		counts[model.ModerationTargetDynamic] = int64(len(dyns))
		if includeType(model.ModerationTargetDynamic) {
			for i := range dyns {
				d := dyns[i]
				src := d.ModerationSource
				if src == "" {
					src = model.ModerationSourceAdminManual
				}
				var parent string
				if d.Major != nil {
					parent = d.Major.Name
				}
				if d.CourseName != "" {
					if parent != "" {
						parent += " · "
					}
					parent += d.CourseName
				}
				dto := hiddenContentDTO{
					TargetType:      model.ModerationTargetDynamic,
					TargetID:        d.ID,
					Title:           "校园动态",
					Snippet:         d.Content,
					ParentTitle:     parent,
					AuthorID:        d.UserID,
					AuthorNickname:  d.User.Nickname,
					AuthorBadge:     d.User.BadgeLabel(),
					AuthorBadgeKind: d.User.BadgeKind(),
					AuthorRole:      d.User.Role,
					Source:          src,
					Reason:          d.HiddenReason,
					HiddenAt:        d.HiddenAt,
					CreatedAt:       d.CreatedAt,
				}
				if matchesFilter(dto) {
					all = append(all, dto)
				}
			}
		}
	}

	// 4. Dynamic comments
	if h.db.Migrator().HasTable(&model.DynamicComment{}) {
		var dcmts []model.DynamicComment
		_ = h.db.Preload("User").Preload("Dynamic").Where("status = ?", model.DynamicStatusHidden).Find(&dcmts).Error
		counts[model.ModerationTargetDynamicComment] = int64(len(dcmts))
		if includeType(model.ModerationTargetDynamicComment) {
			for i := range dcmts {
				dc := dcmts[i]
				src := dc.ModerationSource
				if src == "" {
					src = model.ModerationSourceAutoAPI
				}
				dto := hiddenContentDTO{
					TargetType:      model.ModerationTargetDynamicComment,
					TargetID:        dc.ID,
					Title:           "动态评论",
					Snippet:         dc.Content,
					ParentTitle:     trimRunes(dc.Dynamic.Content, 40),
					AuthorID:        dc.UserID,
					AuthorNickname:  dc.User.Nickname,
					AuthorBadge:     dc.User.BadgeLabel(),
					AuthorBadgeKind: dc.User.BadgeKind(),
					AuthorRole:      dc.User.Role,
					Source:          src,
					Reason:          dc.ModerationReason,
					HiddenAt:        dc.AutoHiddenAt,
					CreatedAt:       dc.CreatedAt,
				}
				if matchesFilter(dto) {
					all = append(all, dto)
				}
			}
		}
	}

	// 5. Collections
	if h.db.Migrator().HasTable(&model.Collection{}) {
		var cols []model.Collection
		_ = h.db.Preload("User").Where("status = ?", model.CollectionStatusHidden).Find(&cols).Error
		counts[model.ModerationTargetCollection] = int64(len(cols))
		if includeType(model.ModerationTargetCollection) {
			for i := range cols {
				col := cols[i]
				dto := hiddenContentDTO{
					TargetType:      model.ModerationTargetCollection,
					TargetID:        col.ID,
					Title:           col.Title,
					Snippet:         col.Description,
					AuthorID:        col.UserID,
					AuthorNickname:  col.User.Nickname,
					AuthorBadge:     col.User.BadgeLabel(),
					AuthorBadgeKind: col.User.BadgeKind(),
					AuthorRole:      col.User.Role,
					Source:          model.ModerationSourceAdminManual,
					Reason:          col.HiddenReason,
					HiddenAt:        col.HiddenAt,
					CreatedAt:       col.CreatedAt,
				}
				if matchesFilter(dto) {
					all = append(all, dto)
				}
			}
		}
	}

	sort.Slice(all, func(i, j int) bool {
		ti := all[i].CreatedAt
		if params.Sort == "hidden_at" && all[i].HiddenAt != nil {
			ti = *all[i].HiddenAt
		}
		tj := all[j].CreatedAt
		if params.Sort == "hidden_at" && all[j].HiddenAt != nil {
			tj = *all[j].HiddenAt
		}
		if params.Order == "ASC" {
			return ti.Before(tj)
		}
		return ti.After(tj)
	})

	total := int64(len(all))
	start := (params.Page - 1) * params.PageSize
	if start > len(all) {
		start = len(all)
	}
	end := start + params.PageSize
	if end > len(all) {
		end = len(all)
	}
	pageItems := all[start:end]
	if pageItems == nil {
		pageItems = []hiddenContentDTO{}
	}

	c.JSON(http.StatusOK, gin.H{
		"items":     pageItems,
		"total":     total,
		"page":      params.Page,
		"page_size": params.PageSize,
		"counts":    counts,
	})
}

type moderationTargetReq struct {
	TargetType  string `json:"target_type" binding:"required"`
	TargetID    uint   `json:"target_id" binding:"required"`
	Reason      string `json:"reason"`
	Note        string `json:"note"`
	GrantImmune *bool  `json:"grant_immune"`
}

func (h *AdminHandler) HideContent(c *gin.Context) {
	var req moderationTargetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请指定要临时隐藏的内容类型与 ID"})
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = strings.TrimSpace(req.Note)
	}
	if reason == "" {
		reason = "管理员临时隐藏处理"
	}
	admin := middleware.CurrentUser(c)
	var changed bool
	if err := h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		var err error
		changed, err = hideTargetTx(tx, req.TargetType, req.TargetID, admin.ID, admin.Nickname, model.ModerationSourceAdminManual, reason)
		return err
	}); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "目标内容不存在"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !changed {
		c.JSON(http.StatusOK, gin.H{"message": "目标内容当前已处于隐藏状态"})
		return
	}
	if h.notifSvc != nil {
		if ownerID, title, extra := lookupModerationTargetOwner(h.db, req.TargetType, req.TargetID); ownerID != 0 {
			h.notifSvc.NotifyModerationAction(c.Request.Context(), ownerID, admin.ID, req.TargetType, req.TargetID, title, model.ModerationActionHide, reason, extra)
		}
	}
	c.JSON(http.StatusOK, gin.H{"message": "已临时隐藏该内容（可在管理端随时恢复）"})
}

func (h *AdminHandler) RestoreContent(c *gin.Context) {
	var req moderationTargetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请指定要恢复的内容类型与 ID"})
		return
	}
	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = strings.TrimSpace(req.Reason)
	}
	if note == "" {
		note = "管理员审核恢复为正常可见"
	}
	grantImmune := true
	if req.GrantImmune != nil {
		grantImmune = *req.GrantImmune
	}
	admin := middleware.CurrentUser(c)
	var restored bool
	if err := h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		var err error
		restored, err = restoreTargetTx(tx, req.TargetType, req.TargetID, admin.ID, admin.Nickname, note, grantImmune)
		return err
	}); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "目标内容不存在"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !restored {
		c.JSON(http.StatusOK, gin.H{"message": "目标内容已处于公开状态"})
		return
	}
	if h.notifSvc != nil {
		if ownerID, title, extra := lookupModerationTargetOwner(h.db, req.TargetType, req.TargetID); ownerID != 0 {
			h.notifSvc.NotifyModerationAction(c.Request.Context(), ownerID, admin.ID, req.TargetType, req.TargetID, title, model.ModerationActionRestore, note, extra)
		}
	}
	c.JSON(http.StatusOK, gin.H{"message": "已恢复为正常可见状态"})
}

func lookupModerationTargetOwner(db *gorm.DB, targetType string, targetID uint) (uint, string, map[string]any) {
	switch targetType {
	case model.ModerationTargetMaterial:
		var m model.Material
		if err := db.Select("id, uploader_id, title").First(&m, targetID).Error; err == nil {
			return m.UploaderID, m.Title, map[string]any{"material_id": m.ID}
		}
	case model.ModerationTargetComment:
		var cmt model.Comment
		if err := db.Select("id, user_id, material_id, content").First(&cmt, targetID).Error; err == nil {
			return cmt.UserID, cmt.Content, map[string]any{"material_id": cmt.MaterialID, "comment_id": cmt.ID}
		}
	case model.ModerationTargetDynamic:
		var d model.DynamicPost
		if err := db.Select("id, user_id, content").First(&d, targetID).Error; err == nil {
			return d.UserID, d.Content, map[string]any{"dynamic_id": d.ID}
		}
	case model.ModerationTargetDynamicComment:
		var dc model.DynamicComment
		if err := db.Select("id, user_id, dynamic_id, content").First(&dc, targetID).Error; err == nil {
			return dc.UserID, dc.Content, map[string]any{"dynamic_id": dc.DynamicID, "dynamic_comment_id": dc.ID}
		}
	case model.ModerationTargetCollection:
		var col model.Collection
		if err := db.Select("id, user_id, title").First(&col, targetID).Error; err == nil {
			return col.UserID, col.Title, map[string]any{"collection_id": col.ID}
		}
	}
	return 0, "", nil
}

type batchRestoreItem struct {
	TargetType string `json:"target_type" binding:"required"`
	TargetID   uint   `json:"target_id" binding:"required"`
}

type batchRestoreReq struct {
	Items []batchRestoreItem `json:"items" binding:"required,min=1"`
	Note  string             `json:"note"`
}

func (h *AdminHandler) BatchRestoreContents(c *gin.Context) {
	var req batchRestoreReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要批量恢复的内容"})
		return
	}
	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = "管理员批量恢复为正常可见"
	}
	admin := middleware.CurrentUser(c)
	succeeded := make([]uint, 0, len(req.Items))
	failed := make([]gin.H, 0)
	for _, it := range req.Items {
		if err := h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
			_, err := restoreTargetTx(tx, it.TargetType, it.TargetID, admin.ID, admin.Nickname, note, true)
			return err
		}); err != nil {
			msg := err.Error()
			if errors.Is(err, gorm.ErrRecordNotFound) {
				msg = "目标内容不存在"
			}
			failed = append(failed, gin.H{"id": it.TargetID, "target_type": it.TargetType, "error": msg})
			continue
		}
		succeeded = append(succeeded, it.TargetID)
	}
	c.JSON(http.StatusOK, gin.H{
		"succeeded": succeeded,
		"failed":    failed,
		"total":     len(req.Items),
	})
}

// DeleteHiddenContent permanently deletes a hidden or active target from the moderation workbench.
func (h *AdminHandler) DeleteHiddenContent(c *gin.Context) {
	var req moderationTargetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请指定要删除的内容类型与 ID"})
		return
	}
	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = "管理员确认违规并永久删除"
	}
	admin := middleware.CurrentUser(c)
	ctx := c.Request.Context()

	var err error
	switch req.TargetType {
	case model.ModerationTargetMaterial:
		err = h.deleteMaterialInternal(ctx, req.TargetID, admin.ID, note)
	case model.ModerationTargetComment:
		err = h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var cmt model.Comment
			if e := tx.First(&cmt, req.TargetID).Error; e != nil {
				return e
			}
			return softDeleteCommentTx(tx, &cmt, admin.ID, note)
		})
	case model.ModerationTargetDynamic:
		err = h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var dyn model.DynamicPost
			if e := tx.First(&dyn, req.TargetID).Error; e != nil {
				return e
			}
			return softDeleteDynamicTx(tx, &dyn, admin.ID, admin.Nickname, note)
		})
	case model.ModerationTargetDynamicComment:
		err = h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var dc model.DynamicComment
			if e := tx.First(&dc, req.TargetID).Error; e != nil {
				return e
			}
			if dc.Status == model.DynamicStatusDeleted {
				return nil
			}
			prev := dc.Status
			if e := tx.Model(&dc).Update("status", model.DynamicStatusDeleted).Error; e != nil {
				return e
			}
			if prev == model.DynamicStatusActive {
				if e := tx.Model(&model.DynamicPost{}).Where("id = ?", dc.DynamicID).
					Update("comment_count", gorm.Expr("CASE WHEN comment_count > 1 THEN comment_count - 1 ELSE 0 END")).Error; e != nil {
					return e
				}
			}
			return moderation.RecordModerationLogTx(tx, model.ModerationTargetDynamicComment, dc.ID, dc.Content, model.ModerationActionDelete, &admin.ID, admin.Nickname, model.ModerationSourceAdminManual, note)
		})
	case model.ModerationTargetCollection:
		err = h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var col model.Collection
			if e := tx.First(&col, req.TargetID).Error; e != nil {
				return e
			}
			if e := tx.Where("collection_id = ?", col.ID).Delete(&model.CollectionItem{}).Error; e != nil {
				return e
			}
			if e := tx.Delete(&col).Error; e != nil {
				return e
			}
			return moderation.RecordModerationLogTx(tx, model.ModerationTargetCollection, col.ID, col.Title, model.ModerationActionDelete, &admin.ID, admin.Nickname, model.ModerationSourceAdminManual, note)
		})
	default:
		err = errors.New("不支持的内容类型")
	}

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "目标内容不存在"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已永久删除该内容"})
}

func (h *AdminHandler) ListModerationLogs(c *gin.Context) {
	if !h.db.Migrator().HasTable(&model.ModerationLog{}) {
		c.JSON(http.StatusOK, gin.H{"items": []gin.H{}, "total": 0, "page": 1, "page_size": 20})
		return
	}
	targetType := strings.TrimSpace(c.Query("target_type"))
	action := strings.TrimSpace(c.Query("action"))
	q := strings.TrimSpace(c.Query("q"))
	params := parseListParams(c, map[string]string{
		"created_at": "created_at",
	}, "created_at")

	query := h.db.Model(&model.ModerationLog{})
	if targetType != "" && targetType != "all" {
		query = query.Where("target_type = ?", targetType)
	}
	if action != "" {
		query = query.Where("action = ?", action)
	}
	if q != "" {
		like := "%" + escapeLike(q) + "%"
		query = query.Where("(LOWER(target_snapshot) LIKE LOWER(?) OR LOWER(operator_name) LIKE LOWER(?) OR LOWER(reason) LIKE LOWER(?))", like, like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询操作日志总数失败"})
		return
	}
	var rows []model.ModerationLog
	if err := query.Order(params.Sort + " " + params.Order + ", id DESC").
		Offset((params.Page - 1) * params.PageSize).
		Limit(params.PageSize).
		Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询操作日志失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items":     rows,
		"total":     total,
		"page":      params.Page,
		"page_size": params.PageSize,
	})
}
