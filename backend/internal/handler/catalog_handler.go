package handler

import (
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CatalogHandler struct {
	db *gorm.DB
}

func NewCatalogHandler(db *gorm.DB) *CatalogHandler {
	return &CatalogHandler{db: db}
}

func (h *CatalogHandler) generalMajorID() uint {
	if h.db == nil {
		return 0
	}
	var general model.Major
	if err := h.db.Select("id").Where("code = ?", "GENERAL").First(&general).Error; err != nil {
		return 0
	}
	return general.ID
}

type courseDTO struct {
	ID        uint      `json:"id"`
	MajorID   *uint     `json:"major_id"`
	MajorName string    `json:"major_name,omitempty"`
	College   string    `json:"college,omitempty"`
	Grade     int       `json:"grade"`
	Name      string    `json:"name"`
	IsCustom  bool      `json:"is_custom"`
	CreatedBy *uint     `json:"created_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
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

func normalizeCourseName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func (h *CatalogHandler) ListCourses(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	majorIDStr := strings.TrimSpace(c.Query("major_id"))
	gradeStr := strings.TrimSpace(c.Query("grade"))
	scope := strings.TrimSpace(c.Query("scope"))
	onlyMaterials := strings.TrimSpace(c.Query("only_materials")) == "1"
	includeMaterials := onlyMaterials || strings.TrimSpace(c.Query("include_materials")) == "1"

	var hintMajorID uint
	if majorIDStr != "" {
		if mid, err := strconv.ParseUint(majorIDStr, 10, 64); err == nil && mid > 0 {
			hintMajorID = uint(mid)
		}
	}
	hintGrade := -1
	if gradeStr != "" {
		if g, err := strconv.Atoi(gradeStr); err == nil && g >= 0 && g <= 4 {
			hintGrade = g
		}
	}

	generalID := h.generalMajorID()

	var courses []model.Course
	if !onlyMaterials {
		query := h.db.Model(&model.Course{})
		if scope != "all" {
			if hintMajorID > 0 {
				if generalID > 0 {
					query = query.Where("major_id = ? OR major_id = ? OR major_id IS NULL", hintMajorID, generalID)
				} else {
					query = query.Where("major_id = ? OR major_id IS NULL", hintMajorID)
				}
			}
			if hintGrade > 0 {
				query = query.Where("grade = ? OR grade = 0", hintGrade)
			}
		}
		if q != "" {
			query = query.Where("LOWER(name) LIKE LOWER(?)", "%"+escapeLike(q)+"%")
		}

		if err := query.Order("is_custom ASC, name ASC, id ASC").Limit(400).Find(&courses).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取课程列表失败"})
			return
		}
	}

	var majors []model.Major
	_ = h.db.Find(&majors).Error
	majorMap := make(map[uint]model.Major, len(majors))
	for _, m := range majors {
		majorMap[m.ID] = m
	}

	coursePriority := func(course model.Course) int {
		score := 0
		if hintMajorID > 0 && course.MajorID != nil && *course.MajorID == hintMajorID {
			score += 100
		} else if course.MajorID == nil || (generalID > 0 && *course.MajorID == generalID) {
			score += 50
		}
		if hintGrade >= 0 && (course.Grade == hintGrade || course.Grade == 0) {
			score += 20
		}
		if !course.IsCustom {
			score += 10
		}
		return score
	}

	byNormName := make(map[string]model.Course, len(courses))
	for _, course := range courses {
		key := normalizeCourseName(course.Name)
		if key == "" {
			continue
		}
		prev, exists := byNormName[key]
		if !exists || coursePriority(course) > coursePriority(prev) {
			byNormName[key] = course
		}
	}

	// Include course names from actual active materials so real user-uploaded courses
	// appear cleanly even without preset/seeded course rows.
	if includeMaterials {
		var matCourses []struct {
			MajorID    uint
			CourseName string
			Grade      int
		}
		matQuery := h.db.Model(&model.Material{}).
			Select("major_id, course_name, MIN(grade) AS grade").
			Where("status = ?", model.MaterialStatusActive)
		if scope != "all" && hintMajorID > 0 {
			// Also honor explicit shared Course definitions belonging to the selected major.
			var explicitMajorCourses []string
			_ = h.db.Model(&model.Course{}).Where("major_id = ?", hintMajorID).Pluck("name", &explicitMajorCourses).Error
			normShared := make([]string, 0, len(explicitMajorCourses))
			for _, name := range explicitMajorCourses {
				if n := normalizeCourseName(name); n != "" {
					normShared = append(normShared, n)
				}
			}
			if generalID > 0 && len(normShared) > 0 {
				matQuery = matQuery.Where("(major_id = ? OR major_id = ? OR LOWER(TRIM(course_name)) IN ?)", hintMajorID, generalID, normShared)
			} else if generalID > 0 {
				matQuery = matQuery.Where("(major_id = ? OR major_id = ?)", hintMajorID, generalID)
			} else if len(normShared) > 0 {
				matQuery = matQuery.Where("(major_id = ? OR LOWER(TRIM(course_name)) IN ?)", hintMajorID, normShared)
			} else {
				matQuery = matQuery.Where("major_id = ?", hintMajorID)
			}
		}
		if scope != "all" && hintGrade > 0 {
			matQuery = matQuery.Where("grade = ? OR grade = 0", hintGrade)
		}
		if q != "" {
			matQuery = matQuery.Where("LOWER(course_name) LIKE LOWER(?)", "%"+escapeLike(q)+"%")
		}
		_ = matQuery.Group("major_id, course_name").Find(&matCourses).Error
		for _, mc := range matCourses {
			trimmed := strings.TrimSpace(mc.CourseName)
			key := normalizeCourseName(trimmed)
			if key == "" {
				continue
			}
			mid := mc.MajorID
			cand := model.Course{
				MajorID:  &mid,
				Grade:    mc.Grade,
				Name:     trimmed,
				IsCustom: true,
			}
			if prev, exists := byNormName[key]; !exists || (onlyMaterials && coursePriority(cand) > coursePriority(prev)) {
				byNormName[key] = cand
			}
		}
	}

	deduped := make([]model.Course, 0, len(byNormName))
	for _, course := range byNormName {
		deduped = append(deduped, course)
	}
	sort.Slice(deduped, func(i, j int) bool {
		pi, pj := coursePriority(deduped[i]), coursePriority(deduped[j])
		if pi != pj {
			return pi > pj
		}
		if deduped[i].IsCustom != deduped[j].IsCustom {
			return !deduped[i].IsCustom
		}
		if deduped[i].Name != deduped[j].Name {
			return deduped[i].Name < deduped[j].Name
		}
		return deduped[i].ID < deduped[j].ID
	})
	if len(deduped) > 200 {
		deduped = deduped[:200]
	}

	items := make([]courseDTO, 0, len(deduped))
	for _, course := range deduped {
		dto := courseDTO{
			ID:        course.ID,
			MajorID:   course.MajorID,
			Grade:     course.Grade,
			Name:      course.Name,
			IsCustom:  course.IsCustom,
			CreatedBy: course.CreatedBy,
			CreatedAt: course.CreatedAt,
		}
		if course.MajorID != nil {
			if m, ok := majorMap[*course.MajorID]; ok {
				dto.MajorName = m.Name
				dto.College = m.College
			}
		} else {
			dto.MajorName = "公共基础"
		}
		items = append(items, dto)
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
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

	generalID := h.generalMajorID()
	var existing model.Course
	tx := h.db.Where("LOWER(TRIM(name)) = LOWER(TRIM(?))", name)
	if req.MajorID != nil && *req.MajorID > 0 {
		if generalID > 0 {
			tx = tx.Where("major_id = ? OR major_id = ? OR major_id IS NULL", *req.MajorID, generalID)
		} else {
			tx = tx.Where("major_id = ? OR major_id IS NULL", *req.MajorID)
		}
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
