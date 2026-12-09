package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestDownloadLimiterPairCooldownAndWindow(t *testing.T) {
	now := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	limiter := newDownloadLimiter(func() time.Time { return now })

	if ok, msg := limiter.allow(10, 1); !ok || msg != "" {
		t.Fatalf("first download should pass, got ok=%v msg=%q", ok, msg)
	}
	if ok, _ := limiter.allow(10, 1); ok {
		t.Fatal("immediate repeat on same material should be rate limited")
	}

	now = now.Add(downloadPairCooldown)
	if ok, msg := limiter.allow(10, 1); !ok {
		t.Fatalf("download after cooldown should pass, got %q", msg)
	}

	// Hit per-user burst limit across distinct materials (2 prior calls + 13 loop calls = 15 total).
	for i := uint64(2); i < downloadUserLimit; i++ {
		if ok, msg := limiter.allow(10, i); !ok {
			t.Fatalf("download #%d should pass before limit, got %q", i, msg)
		}
	}
	if ok, _ := limiter.allow(10, 999); ok {
		t.Fatal("exceeding per-user minute limit should be blocked")
	}

	// Another user remains unaffected.
	if ok, msg := limiter.allow(11, 1); !ok {
		t.Fatalf("other user should not be blocked, got %q", msg)
	}

	// Sliding window expires after 1 minute.
	now = now.Add(downloadUserWindow + time.Second)
	if ok, msg := limiter.allow(10, 999); !ok {
		t.Fatalf("user limit should reset after 1 minute window, got %q", msg)
	}
}

func TestEscapeLike(t *testing.T) {
	if got := escapeLike(`100%_test\path`); got != `100\%\_test\\path` {
		t.Fatalf("escapeLike = %q", got)
	}
	if got := escapeLike("高等数学"); got != "高等数学" {
		t.Fatalf("escapeLike = %q", got)
	}
}

func TestMaterialHandlerValidation(t *testing.T) {
	cfg := &config.Config{MaxUploadSizeBytes: 10 * 1024 * 1024}
	h := NewMaterialHandler(nil, cfg, nil)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, &model.User{ID: 1, Role: model.RoleUser, IsVerified: true})
		c.Next()
	})
	r.GET("/materials/:id", h.Get)
	r.PATCH("/materials/:id", h.Update)
	r.POST("/materials/presign-upload", h.PresignUpload)
	r.POST("/materials/:id/confirm", h.ConfirmUpload)
	r.POST("/materials/:id/download", h.Download)
	r.DELETE("/materials/:id", h.DeleteMine)
	r.POST("/materials/:id/report", h.Report)
	r.POST("/materials/check-duplicate", h.CheckDuplicate)
	r.POST("/materials/:id/preview", h.Preview)
	r.POST("/materials/:id/like", h.ToggleLike)
	r.POST("/materials/:id/favorite", h.ToggleFavorite)
	r.POST("/materials/:id/share", h.Share)

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"get invalid id", http.MethodGet, "/materials/abc", ""},
		{"confirm invalid id", http.MethodPost, "/materials/abc/confirm", ""},
		{"download invalid id", http.MethodPost, "/materials/abc/download", ""},
		{"delete invalid id", http.MethodDelete, "/materials/abc", ""},
		{"report invalid id", http.MethodPost, "/materials/abc/report", `{"reason_type":"spam"}`},
		{"report invalid reason", http.MethodPost, "/materials/1/report", `{"reason_type":"invalid_reason"}`},
		{"presign whitespace course_name", http.MethodPost, "/materials/presign-upload", `{"major_id":1,"course_name":"   ","grade":1,"file_name":"note.pdf","file_size":1024}`},
		{"presign invalid grade", http.MethodPost, "/materials/presign-upload", `{"major_id":1,"course_name":"高数","grade":9,"file_name":"note.pdf","file_size":1024}`},
		{"presign invalid share_scope", http.MethodPost, "/materials/presign-upload", `{"major_id":1,"course_name":"高数","grade":1,"share_scope":"planet","file_name":"note.pdf","file_size":1024}`},
		{"presign zero size", http.MethodPost, "/materials/presign-upload", `{"major_id":1,"course_name":"高数","grade":1,"file_name":"note.pdf","file_size":0}`},
		{"presign oversize", http.MethodPost, "/materials/presign-upload", `{"major_id":1,"course_name":"高数","grade":1,"file_name":"note.pdf","file_size":999999999}`},
		{"presign unsupported ext", http.MethodPost, "/materials/presign-upload", `{"major_id":1,"course_name":"高数","grade":1,"file_name":"malware.exe","file_size":1024}`},
		{"presign invalid hash", http.MethodPost, "/materials/presign-upload", `{"major_id":1,"course_name":"高数","grade":1,"file_name":"note.pdf","file_size":1024,"file_hash":"badhash"}`},
		{"check-duplicate invalid hash", http.MethodPost, "/materials/check-duplicate", `{"file_hash":"not-sha256"}`},
		{"preview invalid id", http.MethodPost, "/materials/abc/preview", ""},
		{"like invalid id", http.MethodPost, "/materials/abc/like", ""},
		{"favorite invalid id", http.MethodPost, "/materials/abc/favorite", ""},
		{"share invalid id", http.MethodPost, "/materials/abc/share", ""},
		{"patch invalid id", http.MethodPatch, "/materials/abc", `{"title":"x"}`},
		{"patch empty body", http.MethodPatch, "/materials/1", `{}`},
		{"patch whitespace title", http.MethodPatch, "/materials/1", `{"title":"   "}`},
		{"patch long title", http.MethodPatch, "/materials/1", fmt.Sprintf(`{"title":"%s"}`, strings.Repeat("a", 201))},
		{"patch long semester", http.MethodPatch, "/materials/1", fmt.Sprintf(`{"semester":"%s"}`, strings.Repeat("s", 33))},
		{"patch invalid category", http.MethodPatch, "/materials/1", `{"category":"other"}`},
		{"patch invalid grade", http.MethodPatch, "/materials/1", `{"grade":9}`},
		{"patch invalid share_scope", http.MethodPatch, "/materials/1", `{"share_scope":"planet"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var bodyReader *bytes.Buffer
			if tc.body != "" {
				bodyReader = bytes.NewBufferString(tc.body)
			} else {
				bodyReader = &bytes.Buffer{}
			}
			req := httptest.NewRequest(tc.method, tc.path, bodyReader)
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body=%s)", w.Code, w.Body.String())
			}
		})
	}
}

func TestNormalizeTagsAndSHA256(t *testing.T) {
	tags := normalizeTags([]string{" 历年真题 ", "历年真题", "a,b", "实验报告", "课件PPT", "思维导图", "学长笔记", "额外标签"})
	if len(tags) != 5 {
		t.Fatalf("expected max 5 deduplicated tags, got %v", tags)
	}
	if !isValidSHA256(strings.Repeat("a", 64)) {
		t.Fatal("expected valid 64-char hex sha256")
	}
	if isValidSHA256("xyz") {
		t.Fatal("expected invalid sha256")
	}
}

func TestMaterialUpdateMetadataAndCategories(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openFullTestDB(t)

	general := model.Major{College: "公共基础与通识", Code: "GENERAL", Name: "公共基础课 / 通识课程"}
	cs := model.Major{College: "计算机学院", Code: "080901", Name: "计算机科学与技术"}
	se := model.Major{College: "计算机学院", Code: "080902", Name: "软件工程"}
	db.Create(&[]model.Major{general, cs, se})
	db.Where("code = ?", "GENERAL").First(&general)
	db.Where("code = ?", "080901").First(&cs)
	db.Where("code = ?", "080902").First(&se)

	uploader := model.User{Email: "up@test.cn", PasswordHash: "x", Nickname: "上传者", MajorID: &cs.ID, Grade: 2, IsVerified: true, Role: model.RoleUser}
	other := model.User{Email: "other@test.cn", PasswordHash: "x", Nickname: "他人", MajorID: &se.ID, Grade: 2, IsVerified: true, Role: model.RoleUser}
	admin := model.User{Email: "adm@test.cn", PasswordHash: "x", Nickname: "管理员", IsVerified: true, Role: model.RoleAdmin}
	db.Create(&uploader)
	db.Create(&other)
	db.Create(&admin)

	courseDS := model.Course{MajorID: &cs.ID, Grade: 2, Name: "数据结构", ShareScope: model.CourseShareMajor}
	courseOS := model.Course{MajorID: &cs.ID, Grade: 3, Name: "操作系统", ShareScope: model.CourseShareMajor}
	db.Create(&courseDS)
	db.Create(&courseOS)

	personalCol := model.Collection{UserID: uploader.ID, Scope: model.CollectionScopePersonal, Title: "我的数据结构合集", Status: model.CollectionStatusActive}
	otherCol := model.Collection{UserID: other.ID, Scope: model.CollectionScopePersonal, Title: "他人的合集", Status: model.CollectionStatusActive}
	publicCol1 := model.Collection{UserID: uploader.ID, Scope: model.CollectionScopePublic, Title: "408 考研精选", Status: model.CollectionStatusActive}
	publicCol2 := model.Collection{UserID: uploader.ID, Scope: model.CollectionScopePublic, Title: "复试真题专题", Status: model.CollectionStatusActive}
	db.Create(&personalCol)
	db.Create(&otherCol)
	db.Create(&publicCol1)
	db.Create(&publicCol2)

	activeMat := model.Material{
		Category: model.MaterialCategoryCourse, Title: "原始标题", Description: "原始描述",
		MajorID: &cs.ID, CourseID: &courseDS.ID, CourseName: "数据结构", Grade: 2,
		FileName: "origin.pdf", FileSize: 2048, FileExt: "pdf", FileHash: strings.Repeat("b", 64),
		BucketID: "b1", StorageKey: "materials/1/2/origin.pdf", UploaderID: uploader.ID, Status: model.MaterialStatusActive,
	}
	pendingMat := model.Material{
		Category: model.MaterialCategoryCourse, Title: "未确认资料", MajorID: &cs.ID, CourseName: "数据结构", Grade: 2,
		FileName: "p.pdf", FileSize: 100, FileExt: "pdf", BucketID: "b1", StorageKey: "k-pending",
		UploaderID: uploader.ID, Status: model.MaterialStatusPending,
	}
	hiddenMat := model.Material{
		Category: model.MaterialCategoryCourse, Title: "隐藏资料", MajorID: &cs.ID, CourseName: "数据结构", Grade: 2,
		FileName: "h.pdf", FileSize: 100, FileExt: "pdf", BucketID: "b1", StorageKey: "k-hidden",
		UploaderID: uploader.ID, Status: model.MaterialStatusHidden,
	}
	deletedMat := model.Material{
		Category: model.MaterialCategoryCourse, Title: "已删资料", MajorID: &cs.ID, CourseName: "数据结构", Grade: 2,
		FileName: "d.pdf", FileSize: 100, FileExt: "pdf", BucketID: "b1", StorageKey: "k-deleted",
		UploaderID: uploader.ID, Status: model.MaterialStatusDeleted,
	}
	db.Create(&activeMat)
	db.Create(&pendingMat)
	db.Create(&hiddenMat)
	db.Create(&deletedMat)

	h := NewMaterialHandler(db, &config.Config{MaxUploadSizeBytes: 10 << 20}, nil)
	var current *model.User
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if current != nil {
			c.Set(middleware.ContextUserKey, current)
		}
		c.Next()
	})
	r.PATCH("/materials/:id", h.Update)

	doPatch := func(id uint, payload string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/materials/%d", id), bytes.NewBufferString(payload))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	// 1. Permission and status checks
	current = &other
	if w := doPatch(activeMat.ID, `{"title":"越权修改"}`); w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-owner, got %d (%s)", w.Code, w.Body.String())
	}
	current = &uploader
	if w := doPatch(99999, `{"title":"不存在"}`); w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing material, got %d", w.Code)
	}
	for _, m := range []model.Material{pendingMat, hiddenMat, deletedMat} {
		if w := doPatch(m.ID, `{"title":"不可改"}`); w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for status=%s, got %d (%s)", m.Status, w.Code, w.Body.String())
		}
	}

	// 2. Partial metadata edit ignores forbidden file/storage fields and normalizes tags
	w := doPatch(activeMat.ID, `{
		"title":"更新后标题",
		"description":"新版简介",
		"semester":"2025-2026-1",
		"tags":[" 历年真题 ","历年真题","学长笔记","a,b","标签4","标签5","多余标签"],
		"file_name":"hacked.exe",
		"file_size":999999,
		"file_ext":"exe",
		"storage_key":"evil/key",
		"bucket_id":"evil-bucket",
		"uploader_id":999
	}`)
	if w.Code != http.StatusOK {
		t.Fatalf("partial patch failed: %d %s", w.Code, w.Body.String())
	}
	var partialRes struct {
		Item materialPublicDTO `json:"item"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &partialRes); err != nil {
		t.Fatalf("decode partial patch response: %v", err)
	}
	if partialRes.Item.Title != "更新后标题" || len(partialRes.Item.Tags) != 5 {
		t.Fatalf("unexpected patch DTO: %+v", partialRes.Item)
	}
	var reloaded model.Material
	db.First(&reloaded, activeMat.ID)
	if reloaded.Title != "更新后标题" || reloaded.Description != "新版简介" || reloaded.Semester != "2025-2026-1" ||
		reloaded.Tags != "历年真题,学长笔记,ab,标签4,标签5" ||
		reloaded.FileName != "origin.pdf" || reloaded.FileSize != 2048 || reloaded.FileExt != "pdf" ||
		reloaded.StorageKey != "materials/1/2/origin.pdf" || reloaded.BucketID != "b1" || reloaded.UploaderID != uploader.ID {
		t.Fatalf("unexpected material after partial patch: %+v", reloaded)
	}

	// 3. Switching course_id without course_name syncs course_name; switching course_name without course_id resolves/creates new Course
	if w := doPatch(activeMat.ID, fmt.Sprintf(`{"course_id":%d}`, courseOS.ID)); w.Code != http.StatusOK {
		t.Fatalf("switch by course_id failed: %d %s", w.Code, w.Body.String())
	}
	db.First(&reloaded, activeMat.ID)
	if reloaded.CourseID == nil || *reloaded.CourseID != courseOS.ID || reloaded.CourseName != "操作系统" {
		t.Fatalf("expected course_id=%d course_name=操作系统, got course_id=%v course_name=%q", courseOS.ID, reloaded.CourseID, reloaded.CourseName)
	}
	if w := doPatch(activeMat.ID, fmt.Sprintf(`{"course_id":%d,"course_name":"数据结构"}`, courseOS.ID)); w.Code != http.StatusBadRequest {
		t.Fatalf("mismatched course_id and course_name should return 400, got %d", w.Code)
	}
	if w := doPatch(activeMat.ID, fmt.Sprintf(`{"course_name":"计算机网络","major_id":%d,"grade":2,"share_scope":"shared","shared_major_ids":[%d],"collection_id":%d}`, se.ID, se.ID, personalCol.ID)); w.Code != http.StatusOK {
		t.Fatalf("switch course_name & share failed: %d %s", w.Code, w.Body.String())
	}
	db.First(&reloaded, activeMat.ID)
	if reloaded.CourseID == nil || *reloaded.CourseID == courseOS.ID || reloaded.CourseName != "计算机网络" ||
		reloaded.MajorID == nil || *reloaded.MajorID != se.ID || reloaded.Grade != 2 {
		t.Fatalf("expected switched course 计算机网络 under SE grade 2, got %+v", reloaded)
	}
	// Personal collection validation errors
	if w := doPatch(activeMat.ID, fmt.Sprintf(`{"collection_id":%d}`, otherCol.ID)); w.Code != http.StatusForbidden {
		t.Fatalf("other user's collection should 403, got %d", w.Code)
	}
	if w := doPatch(activeMat.ID, fmt.Sprintf(`{"collection_id":%d}`, publicCol1.ID)); w.Code != http.StatusBadRequest {
		t.Fatalf("public collection in course mode should 400, got %d", w.Code)
	}

	// 4. Switch course -> major requires public collection_id, clears course fields, and attaches collections
	if w := doPatch(activeMat.ID, `{"category":"major"}`); w.Code != http.StatusBadRequest {
		t.Fatalf("course->major without collection_id should 400, got %d", w.Code)
	}
	if w := doPatch(activeMat.ID, fmt.Sprintf(`{"category":"major","collection_id":%d}`, personalCol.ID)); w.Code != http.StatusBadRequest {
		t.Fatalf("course->major with personal collection should 400, got %d", w.Code)
	}
	if w := doPatch(activeMat.ID, fmt.Sprintf(`{"category":"major","collection_id":%d,"personal_collection_id":%d}`, publicCol1.ID, personalCol.ID)); w.Code != http.StatusOK {
		t.Fatalf("course->major failed: %d %s", w.Code, w.Body.String())
	}
	db.First(&reloaded, activeMat.ID)
	if reloaded.Category != model.MaterialCategoryMajor || reloaded.MajorID != nil || reloaded.CourseID != nil || reloaded.CourseName != "" || reloaded.Grade != 0 {
		t.Fatalf("expected cleared course fields on major category, got %+v", reloaded)
	}

	// 5. Admin edits title while staying in major category without re-specifying collection_id, then switches public collection
	current = &admin
	if w := doPatch(activeMat.ID, `{"title":"管理员修订标题"}`); w.Code != http.StatusOK {
		t.Fatalf("admin patch major material failed: %d %s", w.Code, w.Body.String())
	}
	if w := doPatch(activeMat.ID, fmt.Sprintf(`{"collection_id":%d}`, publicCol2.ID)); w.Code != http.StatusOK {
		t.Fatalf("switch public collection failed: %d %s", w.Code, w.Body.String())
	}
	var pubLinks []model.CollectionItem
	db.Where("material_id = ? AND collection_id IN ?", activeMat.ID, []uint{publicCol1.ID, publicCol2.ID}).Find(&pubLinks)
	if len(pubLinks) != 1 || pubLinks[0].CollectionID != publicCol2.ID {
		t.Fatalf("expected public collection replaced with publicCol2, got %+v", pubLinks)
	}

	// 6. Switch major -> course clears public collection link and re-links course
	current = &uploader
	if w := doPatch(activeMat.ID, fmt.Sprintf(`{"category":"course","major_id":%d}`, cs.ID)); w.Code != http.StatusBadRequest {
		t.Fatalf("major->course without course_name should 400, got %d", w.Code)
	}
	if w := doPatch(activeMat.ID, fmt.Sprintf(`{"category":"course","major_id":%d,"course_name":"数据结构","grade":2}`, cs.ID)); w.Code != http.StatusOK {
		t.Fatalf("major->course failed: %d %s", w.Code, w.Body.String())
	}
	db.First(&reloaded, activeMat.ID)
	if reloaded.Category != model.MaterialCategoryCourse || reloaded.CourseID == nil || *reloaded.CourseID != courseDS.ID || reloaded.CourseName != "数据结构" {
		t.Fatalf("expected restored course DS, got %+v", reloaded)
	}
	var leftoverPubCount int64
	db.Model(&model.CollectionItem{}).Where("material_id = ? AND collection_id = ?", activeMat.ID, publicCol2.ID).Count(&leftoverPubCount)
	if leftoverPubCount != 0 {
		t.Fatalf("expected public collection link removed after switching back to course")
	}
}
