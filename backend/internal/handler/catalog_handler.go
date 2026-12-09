package handler

import (
	"errors"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CatalogHandler struct {
	db *gorm.DB
}

func NewCatalogHandler(db *gorm.DB) *CatalogHandler {
	return &CatalogHandler{db: db}
}

func generalMajorIDFromDB(db *gorm.DB) uint {
	if db == nil {
		return 0
	}
	var general model.Major
	if err := db.Select("id").Where("code = ?", "GENERAL").First(&general).Error; err != nil {
		return 0
	}
	return general.ID
}

func (h *CatalogHandler) generalMajorID() uint {
	return generalMajorIDFromDB(h.db)
}

func isValidCourseShareScope(scope string) bool {
	switch strings.TrimSpace(scope) {
	case "", model.CourseShareMajor, model.CourseShareShared, model.CourseShareAll:
		return true
	default:
		return false
	}
}

func dedupePositiveUintIDs(ids []uint) []uint {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[uint]bool, len(ids))
	out := make([]uint, 0, len(ids))
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func formatUintIDsCSV(ids []uint) string {
	uniq := dedupePositiveUintIDs(ids)
	if len(uniq) == 0 {
		return ""
	}
	parts := make([]string, 0, len(uniq))
	for _, id := range uniq {
		parts = append(parts, strconv.FormatUint(uint64(id), 10))
	}
	return strings.Join(parts, ",")
}

func parseUintIDsCSV(raw string) []uint {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	rawIDs := make([]uint, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" {
			continue
		}
		if id, err := strconv.ParseUint(trimmed, 10, 64); err == nil && id > 0 {
			rawIDs = append(rawIDs, uint(id))
		}
	}
	return dedupePositiveUintIDs(rawIDs)
}

func validateSharedMajorIDs(db *gorm.DB, rawIDs []uint) ([]uint, bool, error) {
	uniq := dedupePositiveUintIDs(rawIDs)
	if len(uniq) == 0 {
		return nil, false, nil
	}
	if db == nil {
		return nil, false, errors.New("数据库未初始化")
	}
	var majors []model.Major
	if err := db.Select("id, code").Where("id IN ?", uniq).Find(&majors).Error; err != nil {
		return nil, false, err
	}
	if len(majors) != len(uniq) {
		return nil, false, errors.New("部分所选共享专业不存在")
	}
	generalID := generalMajorIDFromDB(db)
	hasGeneral := false
	filtered := make([]uint, 0, len(uniq))
	for _, id := range uniq {
		if generalID > 0 && id == generalID {
			hasGeneral = true
			continue
		}
		filtered = append(filtered, id)
	}
	return filtered, hasGeneral, nil
}

func validateMajorGradesMap(db *gorm.DB, raw map[uint]int) (map[uint]int, []uint, bool, error) {
	if len(raw) == 0 {
		return nil, nil, false, nil
	}
	ids := make([]uint, 0, len(raw))
	for mid, g := range raw {
		if mid == 0 {
			return nil, nil, false, errors.New("共享专业 ID 无效")
		}
		if g < 0 || g > 4 {
			return nil, nil, false, errors.New("年级必须为 0（通用）或 1~4（大一~大四）")
		}
		ids = append(ids, mid)
	}
	filteredIDs, hasGeneral, err := validateSharedMajorIDs(db, ids)
	if err != nil {
		return nil, nil, false, err
	}
	out := make(map[uint]int, len(filteredIDs))
	for _, mid := range filteredIDs {
		out[mid] = raw[mid]
	}
	return out, filteredIDs, hasGeneral, nil
}

// resolveVisibleCourseNamesForMajors returns normalized course names visible to any of majorIDs,
// covering major-specific courses, GENERAL/global courses, explicit CourseMajor links,
// and active materials uploaded directly to those majors or GENERAL.
func resolveVisibleCourseNamesForMajors(db *gorm.DB, majorIDs []uint) []string {
	if db == nil || len(majorIDs) == 0 {
		return nil
	}
	uniqMajors := dedupePositiveUintIDs(majorIDs)
	if len(uniqMajors) == 0 {
		return nil
	}
	generalID := generalMajorIDFromDB(db)

	courseMajorIDs := make([]uint, 0, len(uniqMajors)+1)
	seenMajor := make(map[uint]bool, len(uniqMajors)+1)
	for _, mid := range uniqMajors {
		seenMajor[mid] = true
		courseMajorIDs = append(courseMajorIDs, mid)
	}
	if generalID > 0 && !seenMajor[generalID] {
		courseMajorIDs = append(courseMajorIDs, generalID)
	}

	var linkedCourseIDs []uint
	if db.Migrator().HasTable(&model.CourseMajor{}) {
		_ = db.Model(&model.CourseMajor{}).
			Where("major_id IN ?", uniqMajors).
			Pluck("course_id", &linkedCourseIDs).Error
		linkedCourseIDs = dedupePositiveUintIDs(linkedCourseIDs)
	}

	nameSet := make(map[string]struct{})
	var presetNames []string
	courseQuery := db.Model(&model.Course{})
	if len(linkedCourseIDs) > 0 {
		courseQuery = courseQuery.Where("major_id IN ? OR major_id IS NULL OR share_scope = ? OR id IN ?", courseMajorIDs, model.CourseShareAll, linkedCourseIDs)
	} else {
		courseQuery = courseQuery.Where("major_id IN ? OR major_id IS NULL OR share_scope = ?", courseMajorIDs, model.CourseShareAll)
	}
	_ = courseQuery.Pluck("LOWER(TRIM(name))", &presetNames).Error
	for _, n := range presetNames {
		if trimmed := strings.TrimSpace(n); trimmed != "" {
			nameSet[trimmed] = struct{}{}
		}
	}

	matMajorIDs := append([]uint{}, uniqMajors...)
	if generalID > 0 && !seenMajor[generalID] {
		matMajorIDs = append(matMajorIDs, generalID)
	}
	var activeMatNames []string
	_ = db.Model(&model.Material{}).
		Where("status = ? AND major_id IN ?", model.MaterialStatusActive, matMajorIDs).
		Pluck("LOWER(TRIM(course_name))", &activeMatNames).Error
	for _, n := range activeMatNames {
		if trimmed := strings.TrimSpace(n); trimmed != "" {
			nameSet[trimmed] = struct{}{}
		}
	}

	if len(nameSet) == 0 {
		return nil
	}
	out := make([]string, 0, len(nameSet))
	for n := range nameSet {
		out = append(out, n)
	}
	return out
}

type visibleCoursesAtGrade struct {
	FixedGradeNames      []string
	MultiGradeNames      []string
	OverriddenOtherNames []string
	NonMatchedNames      []string
}

// resolveVisibleCoursesForMajorsAndGrade returns normalized course names visible to any of majorIDs
// at a specific academic grade (1~4), honoring per-major CourseMajor.Grade overrides.
func resolveVisibleCoursesForMajorsAndGrade(db *gorm.DB, majorIDs []uint, grade int) visibleCoursesAtGrade {
	var res visibleCoursesAtGrade
	if db == nil || len(majorIDs) == 0 || grade <= 0 || grade > 4 {
		return res
	}
	uniqMajors := dedupePositiveUintIDs(majorIDs)
	if len(uniqMajors) == 0 {
		return res
	}
	generalID := generalMajorIDFromDB(db)

	courseMajorIDs := make([]uint, 0, len(uniqMajors)+1)
	seenMajor := make(map[uint]bool, len(uniqMajors)+1)
	for _, mid := range uniqMajors {
		seenMajor[mid] = true
		courseMajorIDs = append(courseMajorIDs, mid)
	}
	if generalID > 0 && !seenMajor[generalID] {
		courseMajorIDs = append(courseMajorIDs, generalID)
	}

	linksByMajorCourse := make(map[uint]map[uint]int, len(uniqMajors))
	linkedCourseSet := make(map[uint]bool)
	if db.Migrator().HasTable(&model.CourseMajor{}) {
		var links []model.CourseMajor
		_ = db.Where("major_id IN ?", uniqMajors).Find(&links).Error
		for _, link := range links {
			byCourse := linksByMajorCourse[link.MajorID]
			if byCourse == nil {
				byCourse = make(map[uint]int)
				linksByMajorCourse[link.MajorID] = byCourse
			}
			byCourse[link.CourseID] = link.Grade
			linkedCourseSet[link.CourseID] = true
		}
	}
	linkedCourseIDs := make([]uint, 0, len(linkedCourseSet))
	for cid := range linkedCourseSet {
		linkedCourseIDs = append(linkedCourseIDs, cid)
	}

	var courses []model.Course
	courseQuery := db.Model(&model.Course{})
	if len(linkedCourseIDs) > 0 {
		courseQuery = courseQuery.Where("major_id IN ? OR major_id IS NULL OR share_scope = ? OR id IN ?", courseMajorIDs, model.CourseShareAll, linkedCourseIDs)
	} else {
		courseQuery = courseQuery.Where("major_id IN ? OR major_id IS NULL OR share_scope = ?", courseMajorIDs, model.CourseShareAll)
	}
	_ = courseQuery.Find(&courses).Error

	fixedSet := make(map[string]bool)
	multiSet := make(map[string]bool)
	overriddenSet := make(map[string]bool)
	allSeenSet := make(map[string]bool)

	for _, c := range courses {
		key := normalizeCourseName(c.Name)
		if key == "" {
			continue
		}
		allSeenSet[key] = true
		for _, mid := range uniqMajors {
			isPrimary := c.MajorID != nil && *c.MajorID == mid
			isGeneralOrAll := c.ShareScope == model.CourseShareAll || c.MajorID == nil || (generalID > 0 && *c.MajorID == generalID)
			linkGrade, hasLink := linksByMajorCourse[mid][c.ID]
			if !isPrimary && !isGeneralOrAll && !hasLink {
				continue
			}
			if hasLink && !isPrimary {
				if linkGrade > 0 {
					if linkGrade == grade {
						fixedSet[key] = true
					} else {
						overriddenSet[key] = true
					}
				} else {
					fixedSet[key] = true
				}
				continue
			}
			if c.Grade == grade {
				fixedSet[key] = true
			} else if c.Grade == 0 {
				multiSet[key] = true
			}
		}
	}

	for key := range allSeenSet {
		if fixedSet[key] {
			res.FixedGradeNames = append(res.FixedGradeNames, key)
			continue
		}
		if multiSet[key] {
			res.MultiGradeNames = append(res.MultiGradeNames, key)
			continue
		}
		res.NonMatchedNames = append(res.NonMatchedNames, key)
		if overriddenSet[key] {
			res.OverriddenOtherNames = append(res.OverriddenOtherNames, key)
		}
	}
	return res
}

type courseMajorBrief struct {
	ID      uint   `json:"id"`
	Name    string `json:"name"`
	College string `json:"college"`
	Grade   int    `json:"grade,omitempty"`
}

type courseDTO struct {
	ID             uint               `json:"id"`
	MajorID        *uint              `json:"major_id"`
	MajorName      string             `json:"major_name,omitempty"`
	College        string             `json:"college,omitempty"`
	Grade          int                `json:"grade"`
	Name           string             `json:"name"`
	ShareScope     string             `json:"share_scope"`
	SharedMajorIDs []uint             `json:"shared_major_ids,omitempty"`
	SharedMajors   []courseMajorBrief `json:"shared_majors,omitempty"`
	MajorGrades    map[uint]int       `json:"major_grades,omitempty"`
	MaterialCount  int64              `json:"material_count"`
	IsCustom       bool               `json:"is_custom"`
	CreatedBy      *uint              `json:"created_by,omitempty"`
	CreatedAt      time.Time          `json:"created_at"`
}

type syncCourseSharingParams struct {
	CourseID         *uint
	CourseName       string
	AnchorMajorID    *uint
	Grade            int
	HasGrade         bool
	ForceGradeUpdate bool
	MajorGrades      map[uint]int
	ShareScope       string
	SharedMajorIDs   []uint
	UserID           *uint
	IsCustom         bool
	BackfillMats     bool
}

// ensureAndSyncCourseSharingTx finds or creates a Course record and additively merges
// share_scope and linked majors without removing previously shared majors.
func ensureAndSyncCourseSharingTx(tx *gorm.DB, params syncCourseSharingParams) (*model.Course, []uint, error) {
	generalID := generalMajorIDFromDB(tx)
	name := strings.TrimSpace(params.CourseName)

	var course model.Course
	var found bool
	if params.CourseID != nil && *params.CourseID > 0 {
		if err := tx.First(&course, *params.CourseID).Error; err == nil {
			found = true
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, err
		}
	}

	if !found && name != "" {
		var candidates []model.Course
		if err := tx.Where("LOWER(TRIM(name)) = LOWER(TRIM(?))", name).
			Order("is_custom ASC, id ASC").
			Find(&candidates).Error; err != nil {
			return nil, nil, err
		}
		if len(candidates) > 0 {
			bestIdx := 0
			bestScore := -1
			for i, cand := range candidates {
				score := 0
				if cand.ShareScope == model.CourseShareAll || cand.MajorID == nil || (generalID > 0 && *cand.MajorID == generalID) {
					score += 100
				}
				if params.AnchorMajorID != nil && cand.MajorID != nil && *cand.MajorID == *params.AnchorMajorID {
					score += 50
				}
				if cand.ShareScope == model.CourseShareShared {
					score += 20
				}
				if !cand.IsCustom {
					score += 10
				}
				if score > bestScore {
					bestScore = score
					bestIdx = i
				}
			}
			course = candidates[bestIdx]
			found = true
		}
	}

	reqScope := strings.TrimSpace(params.ShareScope)
	sharedIDs, hasGeneralInList, err := validateSharedMajorIDs(tx, params.SharedMajorIDs)
	if err != nil {
		return nil, nil, err
	}
	cleanMajorGrades, gradeMajorIDs, hasGeneralInGrades, err := validateMajorGradesMap(tx, params.MajorGrades)
	if err != nil {
		return nil, nil, err
	}
	if hasGeneralInList || hasGeneralInGrades {
		reqScope = model.CourseShareAll
	}
	if params.AnchorMajorID != nil && generalID > 0 && *params.AnchorMajorID == generalID {
		reqScope = model.CourseShareAll
	}

	if !found {
		if name == "" {
			return nil, nil, errors.New("课程名称不能为空")
		}
		initScope := reqScope
		if initScope == "" {
			initScope = model.CourseShareMajor
		}
		if initScope == model.CourseShareShared && len(sharedIDs) == 0 && len(gradeMajorIDs) == 0 {
			initScope = model.CourseShareMajor
		}
		initGrade := params.Grade
		if params.AnchorMajorID != nil && *params.AnchorMajorID > 0 {
			if g, ok := cleanMajorGrades[*params.AnchorMajorID]; ok {
				initGrade = g
			}
		}
		course = model.Course{
			MajorID:    params.AnchorMajorID,
			Grade:      initGrade,
			Name:       name,
			ShareScope: initScope,
			IsCustom:   params.IsCustom,
			CreatedBy:  params.UserID,
		}
		if err := tx.Create(&course).Error; err != nil {
			return nil, nil, err
		}
	}

	effectiveScope := course.ShareScope
	if effectiveScope == "" {
		effectiveScope = model.CourseShareMajor
	}
	if course.MajorID == nil || (generalID > 0 && *course.MajorID == generalID) || reqScope == model.CourseShareAll {
		effectiveScope = model.CourseShareAll
	}

	targetMajorIDs := make([]uint, 0, len(sharedIDs)+len(gradeMajorIDs)+1)
	targetMajorIDs = append(targetMajorIDs, sharedIDs...)
	targetMajorIDs = append(targetMajorIDs, gradeMajorIDs...)
	if params.AnchorMajorID != nil && *params.AnchorMajorID > 0 && (generalID == 0 || *params.AnchorMajorID != generalID) {
		if course.MajorID == nil || *course.MajorID != *params.AnchorMajorID {
			targetMajorIDs = append(targetMajorIDs, *params.AnchorMajorID)
		}
	}
	targetMajorIDs = dedupePositiveUintIDs(targetMajorIDs)

	var addedMajorIDs []uint
	if tx.Migrator().HasTable(&model.CourseMajor{}) && len(targetMajorIDs) > 0 {
		var existingLinks []model.CourseMajor
		_ = tx.Where("course_id = ?", course.ID).Find(&existingLinks).Error
		existingByMajor := make(map[uint]model.CourseMajor, len(existingLinks))
		existingSet := make(map[uint]bool, len(existingLinks)+1)
		if course.MajorID != nil && *course.MajorID > 0 {
			existingSet[*course.MajorID] = true
		}
		for _, link := range existingLinks {
			existingSet[link.MajorID] = true
			existingByMajor[link.MajorID] = link
		}

		for _, mid := range targetMajorIDs {
			if course.MajorID != nil && *course.MajorID == mid {
				continue
			}
			explicitGrade, hasExplicitMajorGrade := cleanMajorGrades[mid]
			desiredGrade := 0
			hasDesiredGrade := false
			if hasExplicitMajorGrade {
				desiredGrade = explicitGrade
				hasDesiredGrade = true
			} else if params.HasGrade {
				desiredGrade = params.Grade
				hasDesiredGrade = true
			}

			if !existingSet[mid] {
				link := model.CourseMajor{
					CourseID:  course.ID,
					MajorID:   mid,
					Grade:     desiredGrade,
					CreatedBy: params.UserID,
				}
				if err := tx.Clauses(clause.OnConflict{
					Columns:   []clause.Column{{Name: "course_id"}, {Name: "major_id"}},
					DoNothing: true,
				}).Create(&link).Error; err != nil {
					return nil, nil, err
				}
				addedMajorIDs = append(addedMajorIDs, mid)
				existingSet[mid] = true
			} else if prev, ok := existingByMajor[mid]; ok && hasDesiredGrade {
				shouldUpdate := false
				if hasExplicitMajorGrade || params.ForceGradeUpdate {
					shouldUpdate = prev.Grade != desiredGrade
				} else if desiredGrade > 0 && prev.Grade == 0 {
					shouldUpdate = true
				}
				if shouldUpdate {
					if err := tx.Model(&model.CourseMajor{}).Where("id = ?", prev.ID).Update("grade", desiredGrade).Error; err != nil {
						return nil, nil, err
					}
				}
			}
		}

		if effectiveScope != model.CourseShareAll {
			var linkCount int64
			_ = tx.Model(&model.CourseMajor{}).Where("course_id = ?", course.ID).Count(&linkCount).Error
			if linkCount > 0 {
				effectiveScope = model.CourseShareShared
			}
		}
	}

	if effectiveScope != course.ShareScope {
		if err := tx.Model(&course).Update("share_scope", effectiveScope).Error; err != nil {
			return nil, nil, err
		}
		course.ShareScope = effectiveScope
	}

	if params.BackfillMats && course.Name != "" {
		_ = tx.Model(&model.Material{}).
			Where("course_id IS NULL AND LOWER(TRIM(course_name)) = LOWER(TRIM(?))", course.Name).
			Update("course_id", course.ID).Error
	}

	return &course, addedMajorIDs, nil
}

func hydrateCourseDTOs(db *gorm.DB, courses []model.Course, majorMap map[uint]model.Major, generalID uint) []courseDTO {
	return hydrateCourseDTOsWithHint(db, courses, majorMap, generalID, 0)
}

func hydrateCourseDTOsWithHint(db *gorm.DB, courses []model.Course, majorMap map[uint]model.Major, generalID uint, hintMajorID uint) []courseDTO {
	if len(courses) == 0 {
		return []courseDTO{}
	}

	normNames := make([]string, 0, len(courses))
	seenNorm := make(map[string]bool, len(courses))
	for _, c := range courses {
		if key := normalizeCourseName(c.Name); key != "" && !seenNorm[key] {
			seenNorm[key] = true
			normNames = append(normNames, key)
		}
	}

	type shareAgg struct {
		canonicalID uint
		hasAll      bool
		hasShared   bool
		majorSet    map[uint]bool
		majorGrades map[uint]int
		matCount    int64
	}
	aggMap := make(map[string]*shareAgg, len(normNames))
	ensureAgg := func(key string) *shareAgg {
		a, ok := aggMap[key]
		if !ok {
			a = &shareAgg{
				majorSet:    make(map[uint]bool),
				majorGrades: make(map[uint]int),
			}
			aggMap[key] = a
		}
		return a
	}

	if db != nil && len(normNames) > 0 {
		var allRows []model.Course
		_ = db.Where("LOWER(TRIM(name)) IN ?", normNames).Order("is_custom ASC, id ASC").Find(&allRows).Error

		courseIDToKey := make(map[uint]string, len(allRows))
		allCourseIDs := make([]uint, 0, len(allRows))
		for _, row := range allRows {
			key := normalizeCourseName(row.Name)
			if key == "" {
				continue
			}
			courseIDToKey[row.ID] = key
			allCourseIDs = append(allCourseIDs, row.ID)
			a := ensureAgg(key)
			if a.canonicalID == 0 {
				a.canonicalID = row.ID
			}
			if row.ShareScope == model.CourseShareAll || row.MajorID == nil || (generalID > 0 && *row.MajorID == generalID) {
				a.hasAll = true
			} else if row.ShareScope == model.CourseShareShared {
				a.hasShared = true
			}
			if row.MajorID != nil && *row.MajorID > 0 && (generalID == 0 || *row.MajorID != generalID) {
				a.majorSet[*row.MajorID] = true
			}
		}

		if len(allCourseIDs) > 0 && db.Migrator().HasTable(&model.CourseMajor{}) {
			var links []model.CourseMajor
			_ = db.Where("course_id IN ?", allCourseIDs).Order("id ASC").Find(&links).Error
			for _, link := range links {
				key, ok := courseIDToKey[link.CourseID]
				if !ok {
					continue
				}
				a := ensureAgg(key)
				if generalID > 0 && link.MajorID == generalID {
					a.hasAll = true
				} else if link.MajorID > 0 {
					a.majorSet[link.MajorID] = true
					a.hasShared = true
					if link.Grade > 0 {
						if _, exists := a.majorGrades[link.MajorID]; !exists || link.CourseID == a.canonicalID {
							a.majorGrades[link.MajorID] = link.Grade
						}
					}
				}
			}
		}

		var matCounts []struct {
			NormName string
			Count    int64
		}
		_ = db.Model(&model.Material{}).
			Select("LOWER(TRIM(course_name)) AS norm_name, COUNT(*) AS count").
			Where("status = ? AND LOWER(TRIM(course_name)) IN ?", model.MaterialStatusActive, normNames).
			Group("LOWER(TRIM(course_name))").
			Scan(&matCounts).Error
		for _, mc := range matCounts {
			if mc.NormName == "" {
				continue
			}
			a := ensureAgg(mc.NormName)
			a.matCount = mc.Count
		}
	}

	items := make([]courseDTO, 0, len(courses))
	for _, course := range courses {
		key := normalizeCourseName(course.Name)
		a := aggMap[key]

		dtoID := course.ID
		if dtoID == 0 && a != nil && a.canonicalID > 0 {
			dtoID = a.canonicalID
		}

		scope := course.ShareScope
		if scope == "" {
			scope = model.CourseShareMajor
		}
		if course.MajorID == nil || (generalID > 0 && *course.MajorID == generalID) {
			scope = model.CourseShareAll
		}

		majorSet := make(map[uint]bool)
		if course.MajorID != nil && *course.MajorID > 0 && (generalID == 0 || *course.MajorID != generalID) {
			majorSet[*course.MajorID] = true
		}
		var matCount int64
		if a != nil {
			matCount = a.matCount
			for mid := range a.majorSet {
				majorSet[mid] = true
			}
			if a.hasAll {
				scope = model.CourseShareAll
			} else if a.hasShared || len(majorSet) > 1 {
				scope = model.CourseShareShared
			}
		}

		sharedIDs := make([]uint, 0, len(majorSet))
		for mid := range majorSet {
			sharedIDs = append(sharedIDs, mid)
		}
		sort.Slice(sharedIDs, func(i, j int) bool {
			mi, mj := majorMap[sharedIDs[i]], majorMap[sharedIDs[j]]
			if mi.SortOrder != mj.SortOrder {
				return mi.SortOrder < mj.SortOrder
			}
			return sharedIDs[i] < sharedIDs[j]
		})
		sharedMajors := make([]courseMajorBrief, 0, len(sharedIDs))
		for _, mid := range sharedIDs {
			if m, ok := majorMap[mid]; ok {
				brief := courseMajorBrief{
					ID:      m.ID,
					Name:    m.Name,
					College: m.College,
				}
				if a != nil && a.majorGrades[mid] > 0 {
					brief.Grade = a.majorGrades[mid]
				}
				sharedMajors = append(sharedMajors, brief)
			}
		}

		effectiveGrade := course.Grade
		if hintMajorID > 0 && a != nil && (course.MajorID == nil || *course.MajorID != hintMajorID) {
			if ov := a.majorGrades[hintMajorID]; ov > 0 {
				effectiveGrade = ov
			}
		}
		var majorGradesCopy map[uint]int
		if a != nil && len(a.majorGrades) > 0 {
			majorGradesCopy = make(map[uint]int, len(a.majorGrades))
			for mid, g := range a.majorGrades {
				majorGradesCopy[mid] = g
			}
		}

		dto := courseDTO{
			ID:             dtoID,
			MajorID:        course.MajorID,
			Grade:          effectiveGrade,
			Name:           course.Name,
			ShareScope:     scope,
			SharedMajorIDs: sharedIDs,
			SharedMajors:   sharedMajors,
			MajorGrades:    majorGradesCopy,
			MaterialCount:  matCount,
			IsCustom:       course.IsCustom,
			CreatedBy:      course.CreatedBy,
			CreatedAt:      course.CreatedAt,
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
	return items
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
	linkedSet := make(map[uint]bool)
	linkedIDs := make([]uint, 0)
	gradeLinkedIDs := make([]uint, 0)
	excludedGradeLinkedIDs := make([]uint, 0)
	linkGradeByCourseID := make(map[uint]int)
	if hintMajorID > 0 && h.db != nil && h.db.Migrator().HasTable(&model.CourseMajor{}) {
		var links []model.CourseMajor
		_ = h.db.Where("major_id = ?", hintMajorID).Find(&links).Error
		for _, link := range links {
			linkedSet[link.CourseID] = true
			linkedIDs = append(linkedIDs, link.CourseID)
			linkGradeByCourseID[link.CourseID] = link.Grade
			if hintGrade > 0 {
				if link.Grade == 0 || link.Grade == hintGrade {
					gradeLinkedIDs = append(gradeLinkedIDs, link.CourseID)
				} else {
					excludedGradeLinkedIDs = append(excludedGradeLinkedIDs, link.CourseID)
				}
			}
		}
	}

	var courses []model.Course
	query := h.db.Model(&model.Course{})
	if scope != "all" {
		if hintMajorID > 0 {
			switch {
			case generalID > 0 && len(linkedIDs) > 0:
				query = query.Where("(major_id = ? OR major_id = ? OR major_id IS NULL OR share_scope = ? OR id IN ?)", hintMajorID, generalID, model.CourseShareAll, linkedIDs)
			case generalID > 0:
				query = query.Where("(major_id = ? OR major_id = ? OR major_id IS NULL OR share_scope = ?)", hintMajorID, generalID, model.CourseShareAll)
			case len(linkedIDs) > 0:
				query = query.Where("(major_id = ? OR major_id IS NULL OR share_scope = ? OR id IN ?)", hintMajorID, model.CourseShareAll, linkedIDs)
			default:
				query = query.Where("(major_id = ? OR major_id IS NULL OR share_scope = ?)", hintMajorID, model.CourseShareAll)
			}
		}
		if hintGrade > 0 {
			if len(gradeLinkedIDs) > 0 {
				query = query.Where("(grade = ? OR grade = 0 OR id IN ?)", hintGrade, gradeLinkedIDs)
			} else {
				query = query.Where("grade = ? OR grade = 0", hintGrade)
			}
			if len(excludedGradeLinkedIDs) > 0 {
				if hintMajorID > 0 {
					query = query.Where("(id NOT IN ? OR major_id = ?)", excludedGradeLinkedIDs, hintMajorID)
				} else {
					query = query.Where("id NOT IN ?", excludedGradeLinkedIDs)
				}
			}
		}
	}
	if q != "" {
		query = query.Where("LOWER(name) LIKE LOWER(?)", "%"+escapeLike(q)+"%")
	}

	if err := query.Order("is_custom ASC, name ASC, id ASC").Limit(400).Find(&courses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取课程列表失败"})
		return
	}

	if onlyMaterials && len(courses) > 0 {
		var matGradeRows []struct {
			NormName string
			Grade    int
		}
		_ = h.db.Model(&model.Material{}).
			Select("LOWER(TRIM(course_name)) AS norm_name, grade").
			Where("status = ? AND course_name != ''", model.MaterialStatusActive).
			Group("LOWER(TRIM(course_name)), grade").
			Scan(&matGradeRows).Error
		activeCourseSet := make(map[string]bool, len(matGradeRows))
		activeCourseGrades := make(map[string]map[int]bool, len(matGradeRows))
		for _, r := range matGradeRows {
			if r.NormName == "" {
				continue
			}
			activeCourseSet[r.NormName] = true
			if activeCourseGrades[r.NormName] == nil {
				activeCourseGrades[r.NormName] = make(map[int]bool)
			}
			activeCourseGrades[r.NormName][r.Grade] = true
		}

		filteredCourses := make([]model.Course, 0, len(courses))
		for _, course := range courses {
			key := normalizeCourseName(course.Name)
			if key == "" || !activeCourseSet[key] {
				continue
			}
			if scope != "all" && hintGrade > 0 && course.Grade == 0 {
				linkGrade, hasLink := linkGradeByCourseID[course.ID]
				isPrimary := hintMajorID > 0 && course.MajorID != nil && *course.MajorID == hintMajorID
				matchedByLink := hasLink && !isPrimary && (linkGrade == 0 || linkGrade == hintGrade)
				if !matchedByLink {
					grades := activeCourseGrades[key]
					if !grades[hintGrade] && !grades[0] {
						continue
					}
				}
			}
			filteredCourses = append(filteredCourses, course)
		}
		courses = filteredCourses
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
		} else if hintMajorID > 0 && course.ID > 0 && linkedSet[course.ID] {
			score += 80
		} else if course.ShareScope == model.CourseShareAll || course.MajorID == nil || (generalID > 0 && *course.MajorID == generalID) {
			score += 50
		}
		effectiveGrade := course.Grade
		if hintMajorID > 0 && (course.MajorID == nil || *course.MajorID != hintMajorID) {
			if lg, ok := linkGradeByCourseID[course.ID]; ok && lg > 0 {
				effectiveGrade = lg
			}
		}
		if hintGrade >= 0 && (effectiveGrade == hintGrade || effectiveGrade == 0) {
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
		var overriddenSet map[string]bool
		if scope != "all" && hintMajorID > 0 && hintGrade > 0 {
			vis := resolveVisibleCoursesForMajorsAndGrade(h.db, []uint{hintMajorID}, hintGrade)
			if len(vis.OverriddenOtherNames) > 0 {
				overriddenSet = make(map[string]bool, len(vis.OverriddenOtherNames))
				for _, n := range vis.OverriddenOtherNames {
					overriddenSet[n] = true
				}
			}
		}

		var matCourses []struct {
			MajorID    uint
			CourseName string
			Grade      int
		}
		matQuery := h.db.Model(&model.Material{}).
			Select("major_id, course_name, MIN(grade) AS grade").
			Where("status = ? AND course_name != ''", model.MaterialStatusActive)
		if scope != "all" && hintMajorID > 0 {
			if hintGrade > 0 {
				if generalID > 0 {
					matQuery = matQuery.Where("(major_id = ? OR major_id = ?)", hintMajorID, generalID)
				} else {
					matQuery = matQuery.Where("major_id = ?", hintMajorID)
				}
			} else {
				normShared := resolveVisibleCourseNamesForMajors(h.db, []uint{hintMajorID})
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
			if overriddenSet[key] && (hintMajorID == 0 || mc.MajorID != hintMajorID) {
				continue
			}
			mid := mc.MajorID
			cand := model.Course{
				MajorID:  &mid,
				Grade:    mc.Grade,
				Name:     trimmed,
				IsCustom: true,
			}
			if prev, exists := byNormName[key]; !exists || (onlyMaterials && prev.ID == 0 && coursePriority(cand) > coursePriority(prev)) {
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

	hintMajorForDTO := uint(0)
	if scope != "all" || hintMajorID > 0 {
		hintMajorForDTO = hintMajorID
	}
	items := hydrateCourseDTOsWithHint(h.db, deduped, majorMap, generalID, hintMajorForDTO)
	c.JSON(http.StatusOK, gin.H{"items": items})
}

type createCourseReq struct {
	MajorID        *uint  `json:"major_id"`
	Grade          int    `json:"grade"`
	Name           string `json:"name" binding:"required"`
	ShareScope     string `json:"share_scope"`
	SharedMajorIDs []uint `json:"shared_major_ids"`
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
	shareScope := strings.TrimSpace(req.ShareScope)
	if !isValidCourseShareScope(shareScope) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "课程共享范围参数无效"})
		return
	}

	if req.MajorID != nil && *req.MajorID > 0 {
		var major model.Major
		if err := h.db.First(&major, *req.MajorID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "所选专业不存在"})
			return
		}
	}

	user := middleware.CurrentUser(c)
	var uid *uint
	if user != nil {
		uid = &user.ID
	}

	var existingCheck model.Course
	existed := h.db.Where("LOWER(TRIM(name)) = LOWER(TRIM(?))", name).First(&existingCheck).Error == nil

	var synced *model.Course
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		cRow, _, err := ensureAndSyncCourseSharingTx(tx, syncCourseSharingParams{
			CourseName:     name,
			AnchorMajorID:  req.MajorID,
			Grade:          req.Grade,
			HasGrade:       req.Grade > 0,
			ShareScope:     shareScope,
			SharedMajorIDs: req.SharedMajorIDs,
			UserID:         uid,
			IsCustom:       true,
			BackfillMats:   true,
		})
		if err != nil {
			return err
		}
		synced = cRow
		return nil
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var majors []model.Major
	_ = h.db.Find(&majors).Error
	majorMap := make(map[uint]model.Major, len(majors))
	for _, m := range majors {
		majorMap[m.ID] = m
	}
	hintMID := uint(0)
	if req.MajorID != nil {
		hintMID = *req.MajorID
	}
	dtos := hydrateCourseDTOsWithHint(h.db, []model.Course{*synced}, majorMap, h.generalMajorID(), hintMID)
	status := http.StatusCreated
	if existed {
		status = http.StatusOK
	}
	c.JSON(status, gin.H{"item": dtos[0], "existed": existed})
}

type linkCourseMajorsReq struct {
	CourseID       *uint        `json:"course_id"`
	CourseName     string       `json:"course_name"`
	AnchorMajorID  *uint        `json:"anchor_major_id"`
	Grade          *int         `json:"grade"`
	MajorGrades    map[uint]int `json:"major_grades"`
	ShareScope     string       `json:"share_scope"`
	SharedMajorIDs []uint       `json:"shared_major_ids"`
}

func (h *CatalogHandler) LinkCourseMajors(c *gin.Context) {
	var req linkCourseMajorsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数格式错误"})
		return
	}
	courseName := strings.TrimSpace(req.CourseName)
	if (req.CourseID == nil || *req.CourseID == 0) && courseName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请指定课程 ID 或课程名称"})
		return
	}
	shareScope := strings.TrimSpace(req.ShareScope)
	if !isValidCourseShareScope(shareScope) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "课程共享范围参数无效"})
		return
	}
	if req.Grade != nil && (*req.Grade < 0 || *req.Grade > 4) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "年级参数无效"})
		return
	}
	for mid, g := range req.MajorGrades {
		if mid == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "共享专业 ID 无效"})
			return
		}
		if g < 0 || g > 4 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "年级参数无效"})
			return
		}
	}
	if shareScope != model.CourseShareAll && len(dedupePositiveUintIDs(req.SharedMajorIDs)) == 0 && len(req.MajorGrades) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请至少选择一个需要关联的专业，或设为全校通用"})
		return
	}
	if h.db == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "数据库未初始化"})
		return
	}

	var existingCourse model.Course
	hasCourse := false
	if req.CourseID != nil && *req.CourseID > 0 {
		if err := h.db.First(&existingCourse, *req.CourseID).Error; err == nil {
			hasCourse = true
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "查询课程失败"})
			return
		}
	}
	if !hasCourse && courseName != "" {
		if err := h.db.Where("LOWER(TRIM(name)) = LOWER(TRIM(?))", courseName).Order("is_custom ASC, id ASC").First(&existingCourse).Error; err == nil {
			hasCourse = true
		}
	}

	var anchorMajorID *uint
	gradeVal := 0
	hasGrade := false
	forceGradeUpdate := false
	if req.Grade != nil {
		gradeVal = *req.Grade
		hasGrade = true
		forceGradeUpdate = true
	}
	if !hasCourse {
		var mat model.Material
		err := h.db.Where("status = ? AND LOWER(TRIM(course_name)) = LOWER(TRIM(?))", model.MaterialStatusActive, courseName).
			Order("created_at ASC").First(&mat).Error
		if err == nil {
			anchorMajorID = mat.MajorID
			if req.Grade == nil && mat.Grade > 0 {
				gradeVal = mat.Grade
				hasGrade = true
			}
			courseName = strings.TrimSpace(mat.CourseName)
		} else if req.AnchorMajorID != nil && *req.AnchorMajorID > 0 {
			var m model.Major
			if err := h.db.First(&m, *req.AnchorMajorID).Error; err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "所选专业不存在"})
				return
			}
			anchorMajorID = req.AnchorMajorID
		} else {
			c.JSON(http.StatusNotFound, gin.H{"error": "未找到对应的已有课程"})
			return
		}
	} else if req.AnchorMajorID != nil && *req.AnchorMajorID > 0 {
		var m model.Major
		if err := h.db.First(&m, *req.AnchorMajorID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "所选专业不存在"})
			return
		}
		anchorMajorID = req.AnchorMajorID
	}

	if shareScope == "" && (len(req.SharedMajorIDs) > 0 || len(req.MajorGrades) > 0) {
		shareScope = model.CourseShareShared
	}

	user := middleware.CurrentUser(c)
	var uid *uint
	if user != nil {
		uid = &user.ID
	}

	var synced *model.Course
	var addedMajorIDs []uint
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		var cid *uint
		if hasCourse {
			cid = &existingCourse.ID
		}
		cRow, added, err := ensureAndSyncCourseSharingTx(tx, syncCourseSharingParams{
			CourseID:         cid,
			CourseName:       courseName,
			AnchorMajorID:    anchorMajorID,
			Grade:            gradeVal,
			HasGrade:         hasGrade,
			ForceGradeUpdate: forceGradeUpdate,
			MajorGrades:      req.MajorGrades,
			ShareScope:       shareScope,
			SharedMajorIDs:   req.SharedMajorIDs,
			UserID:           uid,
			IsCustom:         true,
			BackfillMats:     true,
		})
		if err != nil {
			return err
		}
		synced = cRow
		addedMajorIDs = added
		return nil
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var majors []model.Major
	_ = h.db.Find(&majors).Error
	majorMap := make(map[uint]model.Major, len(majors))
	for _, m := range majors {
		majorMap[m.ID] = m
	}
	hintMID := uint(0)
	if len(req.SharedMajorIDs) == 1 {
		hintMID = req.SharedMajorIDs[0]
	} else if anchorMajorID != nil && *anchorMajorID > 0 {
		hintMID = *anchorMajorID
	}
	dtos := hydrateCourseDTOsWithHint(h.db, []model.Course{*synced}, majorMap, h.generalMajorID(), hintMID)
	msg := "已关联课程到目标专业目录"
	if synced.ShareScope == model.CourseShareAll {
		msg = "已将课程设为全校通用，全部专业目录均可查看"
		if len(addedMajorIDs) > 0 || req.Grade != nil || len(req.MajorGrades) > 0 {
			msg = "已更新课程目录与专业年级设置"
		}
	} else if len(addedMajorIDs) == 0 {
		if req.Grade != nil || len(req.MajorGrades) > 0 {
			msg = "已更新目标专业的课程年级设置"
		} else {
			msg = "目标专业已在共享目录中"
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"message":         msg,
		"item":            dtos[0],
		"added_major_ids": addedMajorIDs,
	})
}

func (h *CatalogHandler) UnlinkCourseMajor(c *gin.Context) {
	courseID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || courseID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的课程 ID"})
		return
	}
	majorID, err := strconv.ParseUint(c.Param("majorId"), 10, 64)
	if err != nil || majorID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的专业 ID"})
		return
	}
	if h.db == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "数据库未初始化"})
		return
	}

	var course model.Course
	if err := h.db.First(&course, courseID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "课程不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询课程失败"})
		return
	}
	if course.MajorID != nil && *course.MajorID == uint(majorID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能取消课程主归属专业的关联"})
		return
	}

	var link model.CourseMajor
	if err := h.db.Where("course_id = ? AND major_id = ?", course.ID, uint(majorID)).First(&link).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "未找到该专业的课程关联记录"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询关联记录失败"})
		return
	}

	user := middleware.CurrentUser(c)
	isAllowed := user != nil && (user.Role == model.RoleAdmin ||
		(link.CreatedBy != nil && *link.CreatedBy == user.ID) ||
		(course.CreatedBy != nil && *course.CreatedBy == user.ID))
	if !isAllowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权移除他人创建的课程关联"})
		return
	}

	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&link).Error; err != nil {
			return err
		}
		if course.ShareScope == model.CourseShareShared {
			var remaining int64
			if err := tx.Model(&model.CourseMajor{}).Where("course_id = ?", course.ID).Count(&remaining).Error; err != nil {
				return err
			}
			if remaining == 0 {
				if err := tx.Model(&course).Update("share_scope", model.CourseShareMajor).Error; err != nil {
					return err
				}
				course.ShareScope = model.CourseShareMajor
			}
		}
		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "移除关联失败"})
		return
	}

	var majors []model.Major
	_ = h.db.Find(&majors).Error
	majorMap := make(map[uint]model.Major, len(majors))
	for _, m := range majors {
		majorMap[m.ID] = m
	}
	dtos := hydrateCourseDTOs(h.db, []model.Course{course}, majorMap, h.generalMajorID())
	c.JSON(http.StatusOK, gin.H{
		"message": "已取消该专业的课程关联",
		"item":    dtos[0],
	})
}
