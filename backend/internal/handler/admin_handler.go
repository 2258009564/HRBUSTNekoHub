package handler

import (
	"context"
	"errors"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/pkg/s3util"
	"hrbust-nekohub/internal/verification"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminHandler struct {
	db        *gorm.DB
	s3Pool    *s3util.Pool
	verifySvc *verification.Service
}

func NewAdminHandler(db *gorm.DB, pool *s3util.Pool, verifySvc *verification.Service) *AdminHandler {
	return &AdminHandler{db: db, s3Pool: pool, verifySvc: verifySvc}
}

type listParams struct {
	Page     int
	PageSize int
	Sort     string
	Order    string
	HasSort  bool
}

// parseListParams reads page / page_size / sort / order. The sort key is matched
// against a whitelist, so it can never be used to inject SQL.
func parseListParams(c *gin.Context, allowedSorts map[string]string, defaultSort string) listParams {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}

	sortKey := strings.TrimSpace(c.Query("sort"))
	column, ok := allowedSorts[sortKey]
	if !ok {
		column = allowedSorts[defaultSort]
	}

	order := "DESC"
	if strings.EqualFold(strings.TrimSpace(c.Query("order")), "asc") {
		order = "ASC"
	}

	return listParams{Page: page, PageSize: pageSize, Sort: column, Order: order, HasSort: ok}
}

func (h *AdminHandler) ListMaterials(c *gin.Context) {
	status := strings.TrimSpace(c.Query("status"))
	q := strings.TrimSpace(c.Query("q"))

	params := parseListParams(c, map[string]string{
		"created_at":     "materials.created_at",
		"title":          "materials.title",
		"file_size":      "materials.file_size",
		"download_count": "materials.download_count",
	}, "created_at")

	query := h.db.Model(&model.Material{}).Preload("Major").Preload("Uploader")
	if status != "" {
		query = query.Where("status = ?", status)
	} else {
		query = query.Where("status != ?", model.MaterialStatusDeleted)
	}
	if q != "" {
		like := "%" + escapeLike(q) + "%"
		query = query.Where("(title ILIKE ? OR course_name ILIKE ? OR file_name ILIKE ?)", like, like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询资料总数失败"})
		return
	}

	var rows []model.Material
	if err := query.Order(params.Sort + " " + params.Order).
		Offset((params.Page - 1) * params.PageSize).
		Limit(params.PageSize).
		Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取管理资料列表失败"})
		return
	}
	items := make([]gin.H, 0, len(rows))
	for i := range rows {
		dto := toMaterialPublicDTO(&rows[i])
		items = append(items, gin.H{
			"id":                  dto.ID,
			"title":               dto.Title,
			"description":         dto.Description,
			"major_id":            dto.MajorID,
			"college":             dto.College,
			"major_name":          dto.MajorName,
			"course_name":         dto.CourseName,
			"grade":               dto.Grade,
			"file_name":           dto.FileName,
			"file_size":           dto.FileSize,
			"file_ext":            dto.FileExt,
			"bucket_id":           rows[i].BucketID,
			"status":              rows[i].Status,
			"uploader_id":         dto.UploaderID,
			"uploader_nickname":   dto.UploaderNickname,
			"uploader_badge":      dto.UploaderBadge,
			"uploader_badge_kind": dto.UploaderBadgeKind,
			"download_count":      dto.DownloadCount,
			"created_at":          dto.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     total,
		"page":      params.Page,
		"page_size": params.PageSize,
	})
}

func (h *AdminHandler) DeleteMaterial(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的资料 ID"})
		return
	}
	admin := middleware.CurrentUser(c)

	if err := h.deleteMaterialInternal(c.Request.Context(), uint(id), admin.ID, "管理员删除资料"); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "资料不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除资料失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "资料已删除"})
}

func (h *AdminHandler) deleteMaterialInternal(ctx context.Context, materialID, adminID uint, note string) error {
	var mat model.Material
	if err := h.db.WithContext(ctx).First(&mat, materialID).Error; err != nil {
		return err
	}
	return softDeleteMaterial(ctx, h.db, h.s3Pool, &mat, adminID, note)
}

func (h *AdminHandler) ListReports(c *gin.Context) {
	status := strings.TrimSpace(c.Query("status"))
	params := parseListParams(c, map[string]string{
		"created_at": "created_at",
		"status":     "status",
	}, "created_at")

	query := h.db.Model(&model.Report{}).
		Preload("Material").Preload("Material.Major").Preload("Material.Uploader").
		Preload("Reporter")
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询举报总数失败"})
		return
	}

	// 默认把待处理排在最前；显式指定 sort 时按用户选择排序。
	order := "CASE WHEN status = 'pending' THEN 0 ELSE 1 END, created_at DESC"
	if params.HasSort {
		order = params.Sort + " " + params.Order
	}

	var rows []model.Report
	if err := query.Order(order).
		Offset((params.Page - 1) * params.PageSize).
		Limit(params.PageSize).
		Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取举报列表失败"})
		return
	}

	items := make([]gin.H, 0, len(rows))
	for i := range rows {
		r := rows[i]
		items = append(items, gin.H{
			"id":                  r.ID,
			"material_id":         r.MaterialID,
			"material_title":      r.Material.Title,
			"material_status":     r.Material.Status,
			"material_course":     r.Material.CourseName,
			"material_major":      r.Material.Major.Name,
			"uploader_name":       r.Material.Uploader.Nickname,
			"uploader_badge":      r.Material.Uploader.BadgeLabel(),
			"uploader_badge_kind": r.Material.Uploader.BadgeKind(),
			"reporter_name":       r.Reporter.Nickname,
			"reporter_email":      r.Reporter.Email,
			"reason_type":         r.ReasonType,
			"detail":              r.Detail,
			"status":              r.Status,
			"admin_note":          r.AdminNote,
			"handled_at":          r.HandledAt,
			"created_at":          r.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     total,
		"page":      params.Page,
		"page_size": params.PageSize,
	})
}

type resolveReportReq struct {
	Action    string `json:"action" binding:"required"` // delete_material | dismiss
	AdminNote string `json:"admin_note"`
}

func (h *AdminHandler) ResolveReport(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的举报 ID"})
		return
	}
	var req resolveReportReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请指定处理动作"})
		return
	}

	var rep model.Report
	if err := h.db.First(&rep, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "举报记录不存在"})
		return
	}
	if rep.Status != model.ReportStatusPending {
		c.JSON(http.StatusConflict, gin.H{"error": "该举报已处理"})
		return
	}

	admin := middleware.CurrentUser(c)
	note := strings.TrimSpace(req.AdminNote)
	now := time.Now()

	switch req.Action {
	case "delete_material":
		if note == "" {
			note = "经核实违规，已删除资料"
		}
		if err := h.deleteMaterialInternal(c.Request.Context(), rep.MaterialID, admin.ID, note); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "删除资料失败: " + err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "已删除被举报资料并完成处理"})
	case "dismiss":
		if note == "" {
			note = "经核实暂未违规，已驳回举报"
		}
		if err := h.db.Model(&rep).Updates(map[string]any{
			"status":     model.ReportStatusDismissed,
			"handled_by": admin.ID,
			"handled_at": &now,
			"admin_note": note,
		}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新举报状态失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "已驳回该举报"})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的处理动作"})
	}
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	params := parseListParams(c, map[string]string{
		"created_at": "created_at",
		"nickname":   "nickname",
		"email":      "email",
	}, "created_at")

	query := h.db.Model(&model.User{})
	if q != "" {
		like := "%" + escapeLike(q) + "%"
		query = query.Where("(email ILIKE ? OR nickname ILIKE ?)", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询用户总数失败"})
		return
	}

	var users []model.User
	if err := query.Preload("Major").Order(params.Sort + " " + params.Order).
		Offset((params.Page - 1) * params.PageSize).
		Limit(params.PageSize).
		Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户列表失败"})
		return
	}
	items := make([]gin.H, 0, len(users))
	for i := range users {
		items = append(items, userDTO(&users[i]))
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     items,
		"total":     total,
		"page":      params.Page,
		"page_size": params.PageSize,
	})
}

type setVerifiedReq struct {
	IsVerified bool   `json:"is_verified"`
	StudentID  string `json:"student_id"`
	Exempt     bool   `json:"exempt"`
}

func (h *AdminHandler) SetUserVerified(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户 ID"})
		return
	}
	var req setVerifiedReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}
	if h.verifySvc == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "认证服务未初始化"})
		return
	}

	var target model.User
	if err := h.db.First(&target, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询用户失败"})
		return
	}

	if req.IsVerified {
		studentID := strings.TrimSpace(req.StudentID)
		if studentID != "" {
			updated, err := h.verifySvc.VerifyUserWithStudentID(c.Request.Context(), uint(id), studentID, model.VerificationMethodManual)
			if err != nil {
				writeVerificationError(c, err)
				return
			}
			c.JSON(http.StatusOK, gin.H{"message": "已绑定学号并授予认证状态", "user": userDTO(updated)})
			return
		}
		if req.Exempt || target.Role == model.RoleAdmin {
			updated, err := h.verifySvc.AdminExemptVerify(c.Request.Context(), uint(id))
			if err != nil {
				writeVerificationError(c, err)
				return
			}
			c.JSON(http.StatusOK, gin.H{"message": "已通过无学号特批授予认证状态", "user": userDTO(updated)})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写学号以绑定校园身份，或勾选无学号特批"})
		return
	}

	updated, err := h.verifySvc.AdminRevokeVerification(c.Request.Context(), uint(id))
	if err != nil {
		writeVerificationError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已撤销认证状态", "user": userDTO(updated)})
}

type setBannedReq struct {
	IsBanned bool `json:"is_banned"`
}

func (h *AdminHandler) SetUserBanned(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户 ID"})
		return
	}
	admin := middleware.CurrentUser(c)
	if uint(id) == admin.ID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能封禁当前登录的管理员账号"})
		return
	}
	var req setBannedReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}
	var target model.User
	if err := h.db.First(&target, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询用户失败"})
		return
	}
	if target.Role == model.RoleAdmin {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能封禁管理员账号"})
		return
	}
	var bannedAt *time.Time
	if req.IsBanned {
		now := time.Now()
		bannedAt = &now
	}
	if err := h.db.Model(&target).Updates(map[string]any{
		"is_banned": req.IsBanned,
		"banned_at": bannedAt,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新封禁状态失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已更新账号封禁状态"})
}

func (h *AdminHandler) ListBuckets(c *gin.Context) {
	var buckets []model.StorageBucket
	if err := h.db.Order("created_at ASC").Find(&buckets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取存储池列表失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": buckets})
}

type createBucketReq struct {
	ID              string `json:"id" binding:"required"`
	Name            string `json:"name" binding:"required"`
	Endpoint        string `json:"endpoint" binding:"required"`
	Region          string `json:"region"`
	Bucket          string `json:"bucket" binding:"required"`
	AccessKeyID     string `json:"access_key_id" binding:"required"`
	SecretAccessKey string `json:"secret_access_key" binding:"required"`
	ForcePathStyle  bool   `json:"force_path_style"`
	QuotaBytes      int64  `json:"quota_bytes"`
}

func (h *AdminHandler) CreateBucket(c *gin.Context) {
	var req createBucketReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写完整的 R2/S3 存储桶配置"})
		return
	}
	if req.Region == "" {
		req.Region = "auto"
	}
	if req.QuotaBytes <= 0 {
		req.QuotaBytes = 10200547328 // ~9.5 GiB
	}
	bucket := model.StorageBucket{
		ID:              strings.TrimSpace(req.ID),
		Name:            strings.TrimSpace(req.Name),
		Endpoint:        strings.TrimSpace(req.Endpoint),
		Region:          strings.TrimSpace(req.Region),
		Bucket:          strings.TrimSpace(req.Bucket),
		AccessKeyID:     strings.TrimSpace(req.AccessKeyID),
		SecretAccessKey: strings.TrimSpace(req.SecretAccessKey),
		ForcePathStyle:  req.ForcePathStyle,
		QuotaBytes:      req.QuotaBytes,
		Enabled:         true,
	}
	if err := h.db.Create(&bucket).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "创建存储桶失败（ID 可能已存在）"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"item": bucket})
}

type updateBucketReq struct {
	Enabled    *bool  `json:"enabled"`
	QuotaBytes *int64 `json:"quota_bytes"`
	Name       string `json:"name"`
}

func (h *AdminHandler) UpdateBucket(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	var req updateBucketReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数格式错误"})
		return
	}
	updates := map[string]any{}
	if req.Enabled != nil {
		updates["enabled"] = *req.Enabled
	}
	if req.QuotaBytes != nil && *req.QuotaBytes > 0 {
		updates["quota_bytes"] = *req.QuotaBytes
	}
	if strings.TrimSpace(req.Name) != "" {
		updates["name"] = strings.TrimSpace(req.Name)
	}
	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "没有需要更新的字段"})
		return
	}
	res := h.db.Model(&model.StorageBucket{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新存储桶失败"})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "存储桶不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已更新存储桶配置"})
}

func (h *AdminHandler) RecalculateBucket(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	var total int64
	if err := h.db.Model(&model.Material{}).
		Where("bucket_id = ? AND status = ?", id, model.MaterialStatusActive).
		Select("COALESCE(SUM(file_size), 0)").
		Scan(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计已用容量失败"})
		return
	}
	res := h.db.Model(&model.StorageBucket{}).Where("id = ?", id).Update("used_bytes", total)
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "写回已用容量失败"})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "存储桶不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"used_bytes": total})
}

type importCourseItem struct {
	MajorCode string `json:"major_code"`
	Grade     int    `json:"grade"`
	Name      string `json:"name" binding:"required"`
}

func (h *AdminHandler) ImportCourses(c *gin.Context) {
	var items []importCourseItem
	if err := c.ShouldBindJSON(&items); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请传入课程 JSON 数组"})
		return
	}
	var majors []model.Major
	_ = h.db.Find(&majors).Error
	codeToID := make(map[string]uint, len(majors))
	for _, m := range majors {
		codeToID[m.Code] = m.ID
	}

	inserted := 0
	for _, item := range items {
		name := strings.TrimSpace(item.Name)
		if name == "" || item.Grade < 0 || item.Grade > 4 {
			continue
		}
		var mid *uint
		majorCode := strings.TrimSpace(item.MajorCode)
		if majorCode != "" {
			id, ok := codeToID[majorCode]
			if !ok {
				continue
			}
			mid = &id
		}
		var existing model.Course
		if err := h.db.Where("name = ? AND grade = ? AND (major_id = ? OR (major_id IS NULL AND ? IS NULL))", name, item.Grade, mid, mid).
			First(&existing).Error; err == nil {
			continue
		}
		if err := h.db.Create(&model.Course{
			MajorID: mid,
			Grade:   item.Grade,
			Name:    name,
		}).Error; err == nil {
			inserted++
		}
	}
	c.JSON(http.StatusOK, gin.H{"inserted": inserted})
}

type batchIDsReq struct {
	IDs []uint `json:"ids" binding:"required,min=1"`
}

// BatchDeleteMaterials deletes several materials in one call and reports
// per-item results so the UI can surface partial failures.
func (h *AdminHandler) BatchDeleteMaterials(c *gin.Context) {
	var req batchIDsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供要删除的资料 ID 列表"})
		return
	}
	admin := middleware.CurrentUser(c)

	succeeded := make([]uint, 0, len(req.IDs))
	failed := make([]gin.H, 0)
	for _, id := range req.IDs {
		if err := h.deleteMaterialInternal(c.Request.Context(), id, admin.ID, "管理员批量删除资料"); err != nil {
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

type batchResolveReq struct {
	IDs       []uint `json:"ids" binding:"required,min=1"`
	Action    string `json:"action" binding:"required"`
	AdminNote string `json:"admin_note"`
}

// BatchResolveReports applies the same action to several pending reports.
func (h *AdminHandler) BatchResolveReports(c *gin.Context) {
	var req batchResolveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供举报 ID 列表与处理动作"})
		return
	}
	if req.Action != "delete_material" && req.Action != "dismiss" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的处理动作"})
		return
	}

	admin := middleware.CurrentUser(c)
	note := strings.TrimSpace(req.AdminNote)
	now := time.Now()

	succeeded := make([]uint, 0, len(req.IDs))
	failed := make([]gin.H, 0)

	for _, id := range req.IDs {
		var rep model.Report
		if err := h.db.First(&rep, id).Error; err != nil {
			failed = append(failed, gin.H{"id": id, "error": "举报记录不存在"})
			continue
		}
		if rep.Status != model.ReportStatusPending {
			failed = append(failed, gin.H{"id": id, "error": "该举报已处理"})
			continue
		}

		itemNote := note
		switch req.Action {
		case "delete_material":
			if itemNote == "" {
				itemNote = "经核实违规，已删除资料"
			}
			if err := h.deleteMaterialInternal(c.Request.Context(), rep.MaterialID, admin.ID, itemNote); err != nil {
				failed = append(failed, gin.H{"id": id, "error": "删除资料失败: " + err.Error()})
				continue
			}
		case "dismiss":
			if itemNote == "" {
				itemNote = "经核实暂未违规，已驳回举报"
			}
			if err := h.db.Model(&rep).Updates(map[string]any{
				"status":     model.ReportStatusDismissed,
				"handled_by": admin.ID,
				"handled_at": &now,
				"admin_note": itemNote,
			}).Error; err != nil {
				failed = append(failed, gin.H{"id": id, "error": "更新举报状态失败"})
				continue
			}
		}

		succeeded = append(succeeded, id)
	}

	c.JSON(http.StatusOK, gin.H{
		"succeeded": succeeded,
		"failed":    failed,
		"total":     len(req.IDs),
	})
}
