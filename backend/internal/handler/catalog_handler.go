package handler

import (
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CatalogHandler struct {
	db *gorm.DB
}

func NewCatalogHandler(db *gorm.DB) *CatalogHandler {
	return &CatalogHandler{db: db}
}

func (h *CatalogHandler) ListMajors(c *gin.Context) {
	var majors []model.Major
	if err := h.db.Order("sort_order ASC, id ASC").Find(&majors).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取专业列表失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": majors})
}

type createMajorReq struct {
	College string `json:"college" binding:"required"`
	Name    string `json:"name" binding:"required"`
	Code    string `json:"code"`
}

func (h *CatalogHandler) CreateMajor(c *gin.Context) {
	var req createMajorReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写学院名称和专业名称"})
		return
	}
	college := strings.TrimSpace(req.College)
	name := strings.TrimSpace(req.Name)
	code := strings.TrimSpace(req.Code)
	if len([]rune(college)) < 2 || len([]rune(college)) > 64 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "学院名称长度需在 2 到 64 个字符之间"})
		return
	}
	if len([]rune(name)) < 2 || len([]rune(name)) > 64 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "专业名称长度需在 2 到 64 个字符之间"})
		return
	}
	if code == "" {
		code = "CUSTOM"
	}

	var existing model.Major
	if err := h.db.Where("college = ? AND name = ?", college, name).First(&existing).Error; err == nil {
		c.JSON(http.StatusOK, gin.H{"item": existing, "existed": true})
		return
	}

	major := model.Major{
		College:   college,
		Code:      code,
		Name:      name,
		IsCustom:  true,
		SortOrder: 999,
	}
	if err := h.db.Create(&major).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "新增专业失败"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"item": major, "existed": false})
}

func (h *CatalogHandler) ListCourses(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	majorIDStr := strings.TrimSpace(c.Query("major_id"))
	gradeStr := strings.TrimSpace(c.Query("grade"))

	query := h.db.Model(&model.Course{})
	if majorIDStr != "" {
		if mid, err := strconv.ParseUint(majorIDStr, 10, 64); err == nil && mid > 0 {
			query = query.Where("major_id = ? OR major_id IS NULL", mid)
		}
	}
	if gradeStr != "" {
		if g, err := strconv.Atoi(gradeStr); err == nil && g >= 0 && g <= 4 {
			if g > 0 {
				query = query.Where("grade = ? OR grade = 0", g)
			}
		}
	}
	if q != "" {
		query = query.Where("name ILIKE ?", "%"+escapeLike(q)+"%")
	}

	var courses []model.Course
	if err := query.Order("is_custom ASC, name ASC").Limit(200).Find(&courses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取课程列表失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": courses})
}

type createCourseReq struct {
	MajorID *uint  `json:"major_id"`
	Grade   int    `json:"grade"`
	Name    string `json:"name" binding:"required"`
}

func (h *CatalogHandler) CreateCourse(c *gin.Context) {
	var req createCourseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入课程名称"})
		return
	}
	name := strings.TrimSpace(req.Name)
	if len([]rune(name)) < 2 || len([]rune(name)) > 80 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "课程名称长度需在 2 到 80 个字符之间"})
		return
	}
	if req.Grade < 0 || req.Grade > 4 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "年级参数无效"})
		return
	}

	var existing model.Course
	tx := h.db.Where("name = ?", name)
	if req.MajorID != nil && *req.MajorID > 0 {
		tx = tx.Where("major_id = ? OR major_id IS NULL", *req.MajorID)
	}
	if err := tx.First(&existing).Error; err == nil {
		c.JSON(http.StatusOK, gin.H{"item": existing, "existed": true})
		return
	}

	user := middleware.CurrentUser(c)
	var uid *uint
	if user != nil {
		uid = &user.ID
	}
	course := model.Course{
		MajorID:   req.MajorID,
		Grade:     req.Grade,
		Name:      name,
		IsCustom:  true,
		CreatedBy: uid,
	}
	if err := h.db.Create(&course).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "新增课程失败"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"item": course, "existed": false})
}
