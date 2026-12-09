package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/pkg/s3util"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func openFullTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.Major{},
		&model.Course{},
		&model.CourseMajor{},
		&model.StorageBucket{},
		&model.Material{},
		&model.MaterialOutdatedFeedback{},
		&model.MaterialLike{},
		&model.MaterialFavorite{},
		&model.Comment{},
		&model.CommentLike{},
		&model.CommentFavorite{},
		&model.Report{},
		&model.Collection{},
		&model.CollectionItem{},
		&model.UserFollow{},
		&model.DynamicPost{},
		&model.DynamicLike{},
		&model.DynamicComment{},
		&model.DynamicCommentLike{},
		&model.ModerationLog{},
		&model.AuditLog{},
	); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	return db
}

func TestOfficePreviewContentTypesAndPresign(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openFullTestDB(t)

	bucket := model.StorageBucket{
		ID: "r2-test", Name: "TestBucket", Endpoint: "https://example.r2.cloudflarestorage.com",
		Region: "auto", Bucket: "nekohub", AccessKeyID: "ak", SecretAccessKey: "sk",
		QuotaBytes: 10 << 30, UsedBytes: 6000, Enabled: true,
	}
	db.Create(&bucket)
	major := model.Major{College: "计算机学院", Code: "CS", Name: "计算机科学与技术"}
	db.Create(&major)
	user := model.User{Email: "u@test.com", PasswordHash: "x", Nickname: "测试同学", IsVerified: true, Role: model.RoleUser}
	db.Create(&user)

	cfg := &config.Config{MaxUploadSizeBytes: 100 << 20, DownloadURLTTL: 60 * time.Second}
	pool := s3util.NewPool(db)
	matH := NewMaterialHandler(db, cfg, pool)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, &user)
		c.Next()
	})
	r.GET("/materials/:id", matH.Get)
	r.POST("/materials/:id/preview", matH.Preview)
	r.POST("/materials/:id/download", matH.Download)

	expectedMIME := map[string]string{
		"doc":  "application/msword",
		"docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"ppt":  "application/vnd.ms-powerpoint",
		"pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
		"xls":  "application/vnd.ms-excel",
		"xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	}

	for ext, wantCT := range expectedMIME {
		mat := model.Material{
			Title: "Office-" + ext, MajorID: &major.ID, CourseName: "软件工程", Grade: 2,
			FileName: "doc." + ext, FileSize: 1024, FileExt: ext,
			BucketID: bucket.ID, StorageKey: "materials/1/2/test." + ext,
			UploaderID: user.ID, Status: model.MaterialStatusActive,
			IsOutdated: ext == "docx",
		}
		db.Create(&mat)

		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, fmt.Sprintf("/materials/%d/preview", mat.ID), nil))
		if w.Code != http.StatusOK {
			t.Fatalf("preview .%s failed: code=%d body=%s", ext, w.Code, w.Body.String())
		}
		var resp struct {
			PreviewURL  string `json:"preview_url"`
			FileExt     string `json:"file_ext"`
			ContentType string `json:"content_type"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode preview resp: %v", err)
		}
		if resp.ContentType != wantCT || resp.FileExt != ext || !strings.HasPrefix(resp.PreviewURL, "https://") {
			t.Fatalf("unexpected preview resp for .%s: %+v", ext, resp)
		}
	}

	// Outdated docx material retains download permission
	var outdatedDocx model.Material
	db.Where("file_ext = ?", "docx").First(&outdatedDocx)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, fmt.Sprintf("/materials/%d/download", outdatedDocx.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("outdated material should still be downloadable, got %d body=%s", w.Code, w.Body.String())
	}

	// Hidden material blocks preview/download/get
	hiddenMat := model.Material{
		Title: "HiddenDoc", MajorID: &major.ID, CourseName: "软件工程", Grade: 2,
		FileName: "hidden.docx", FileSize: 1024, FileExt: "docx",
		BucketID: bucket.ID, StorageKey: "materials/1/2/hidden.docx",
		UploaderID: user.ID, Status: model.MaterialStatusHidden,
	}
	db.Create(&hiddenMat)
	for _, path := range []string{
		fmt.Sprintf("/materials/%d", hiddenMat.ID),
		fmt.Sprintf("/materials/%d/preview", hiddenMat.ID),
		fmt.Sprintf("/materials/%d/download", hiddenMat.ID),
	} {
		w = httptest.NewRecorder()
		method := http.MethodPost
		if !strings.Contains(path, "/preview") && !strings.Contains(path, "/download") {
			method = http.MethodGet
		}
		r.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		if w.Code != http.StatusNotFound {
			t.Fatalf("hidden material %s should return 404, got %d", path, w.Code)
		}
	}

	// Non-previewable zip returns 400
	zipMat := model.Material{
		Title: "Archive", MajorID: &major.ID, CourseName: "软件工程", Grade: 2,
		FileName: "code.zip", FileSize: 1024, FileExt: "zip",
		BucketID: bucket.ID, StorageKey: "materials/1/2/code.zip",
		UploaderID: user.ID, Status: model.MaterialStatusActive,
	}
	db.Create(&zipMat)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, fmt.Sprintf("/materials/%d/preview", zipMat.ID), nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("zip preview should return 400, got %d", w.Code)
	}
}

func TestMaterialOutdatedTagAndFeedbackFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openFullTestDB(t)

	major := model.Major{College: "自动化学院", Code: "AUTO", Name: "自动化"}
	db.Create(&major)
	uploader := model.User{Email: "up@test.com", PasswordHash: "x", Nickname: "上传者", IsVerified: true, Role: model.RoleUser}
	student := model.User{Email: "stu@test.com", PasswordHash: "x", Nickname: "注册用户", IsVerified: false, Role: model.RoleUser}
	banned := model.User{Email: "ban@test.com", PasswordHash: "x", Nickname: "禁言用户", IsVerified: true, IsBanned: true, Role: model.RoleUser}
	admin := model.User{Email: "adm@test.com", PasswordHash: "x", Nickname: "管理员", IsVerified: true, Role: model.RoleAdmin}
	for _, u := range []*model.User{&uploader, &student, &banned, &admin} {
		db.Create(u)
	}

	mat1 := model.Material{
		Title: "2022版期末试卷", MajorID: &major.ID, CourseName: "自动控制原理", Grade: 3,
		FileName: "2022.pdf", FileSize: 2048, FileExt: "pdf", BucketID: "b1", StorageKey: "k1",
		UploaderID: uploader.ID, Status: model.MaterialStatusActive,
	}
	mat2 := model.Material{
		Title: "2026最新版大纲", MajorID: &major.ID, CourseName: "自动控制原理", Grade: 3,
		FileName: "2026.pdf", FileSize: 2048, FileExt: "pdf", BucketID: "b1", StorageKey: "k2",
		UploaderID: uploader.ID, Status: model.MaterialStatusActive,
	}
	db.Create(&mat1)
	db.Create(&mat2)

	matH := NewMaterialHandler(db, &config.Config{}, nil)
	adminH := NewAdminHandler(db, nil, nil)

	var current *model.User
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if current != nil {
			c.Set(middleware.ContextUserKey, current)
		}
		c.Next()
	})
	r.GET("/materials", matH.List)
	r.PATCH("/materials/:id/outdated", matH.SetOutdated)
	r.POST("/materials/:id/outdated-feedback", middleware.NotBanned(), matH.SubmitOutdatedFeedback)
	r.GET("/materials/:id/outdated-feedbacks", matH.ListOutdatedFeedbacks)
	r.POST("/materials/:id/outdated-feedbacks/dismiss", matH.DismissOutdatedFeedbacks)
	r.PATCH("/admin/materials/:id/outdated", middleware.AdminRequired(), adminH.SetMaterialOutdated)
	r.POST("/admin/materials/batch-outdated", middleware.AdminRequired(), adminH.BatchSetMaterialsOutdated)

	// 1. Non-uploader cannot directly toggle outdated tag -> 403
	current = &student
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/materials/%d/outdated", mat1.ID), bytes.NewBufferString(`{"is_outdated":true}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("non-uploader set outdated should 403, got %d", w.Code)
	}

	// 2. Banned user cannot submit outdated feedback -> 403
	current = &banned
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/materials/%d/outdated-feedback", mat1.ID), bytes.NewBufferString(`{"reason":"旧版"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("banned feedback should 403, got %d", w.Code)
	}

	// 3. Registered (unverified) user submits outdated feedback -> 201 and increments count
	current = &student
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/materials/%d/outdated-feedback", mat1.ID), bytes.NewBufferString(`{"reason":"2026年教材已换新版"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("student outdated feedback failed: %d %s", w.Code, w.Body.String())
	}
	var refreshed1 model.Material
	db.First(&refreshed1, mat1.ID)
	if refreshed1.OutdatedFeedbackCount != 1 {
		t.Fatalf("expected outdated_feedback_count=1, got %d", refreshed1.OutdatedFeedbackCount)
	}

	// 4. Uploader reads feedbacks -> sees student's reason
	current = &uploader
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/materials/%d/outdated-feedbacks", mat1.ID), nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "2026年教材已换新版") {
		t.Fatalf("uploader list feedbacks unexpected: code=%d body=%s", w.Code, w.Body.String())
	}

	// 5. Uploader marks material as outdated -> accepts feedbacks, resets pending count, sets outdated fields
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/materials/%d/outdated", mat1.ID), bytes.NewBufferString(`{"is_outdated":true,"reason":"大纲已更新，仍可参考基础题型"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("uploader set outdated failed: %d %s", w.Code, w.Body.String())
	}
	db.First(&refreshed1, mat1.ID)
	if !refreshed1.IsOutdated || refreshed1.OutdatedFeedbackCount != 0 || refreshed1.OutdatedReason != "大纲已更新，仍可参考基础题型" {
		t.Fatalf("unexpected material outdated state: %+v", refreshed1)
	}

	// 6. List filtering: default shows both, outdated=only shows mat1, outdated=exclude shows mat2
	for _, tc := range []struct {
		query    string
		want1    bool
		want2    bool
	}{
		{"", true, true},
		{"?outdated=only", true, false},
		{"?outdated=exclude", false, true},
	} {
		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/materials"+tc.query, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("list %s failed: %d", tc.query, w.Code)
		}
		has1 := strings.Contains(w.Body.String(), "2022版期末试卷")
		has2 := strings.Contains(w.Body.String(), "2026最新版大纲")
		if has1 != tc.want1 || has2 != tc.want2 {
			t.Fatalf("filter %s got has1=%v has2=%v, want (%v,%v)", tc.query, has1, has2, tc.want1, tc.want2)
		}
	}

	// 7. Student submits feedback on mat2, uploader dismisses it
	current = &student
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/materials/%d/outdated-feedback", mat2.ID), bytes.NewBufferString(`{"reason":"误触"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("feedback on mat2 failed: %d", w.Code)
	}
	current = &uploader
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, fmt.Sprintf("/materials/%d/outdated-feedbacks/dismiss", mat2.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("dismiss outdated feedbacks failed: %d", w.Code)
	}
	var refreshed2 model.Material
	db.First(&refreshed2, mat2.ID)
	if refreshed2.OutdatedFeedbackCount != 0 {
		t.Fatalf("expected mat2 feedback count reset to 0, got %d", refreshed2.OutdatedFeedbackCount)
	}

	// 8. Admin batch unmarks mat1
	current = &admin
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/admin/materials/batch-outdated", bytes.NewBufferString(fmt.Sprintf(`{"ids":[%d],"is_outdated":false}`, mat1.ID)))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("admin batch outdated failed: %d", w.Code)
	}
	db.First(&refreshed1, mat1.ID)
	if refreshed1.IsOutdated {
		t.Fatal("expected admin batch unmark outdated to clear IsOutdated")
	}
}

func TestDynamicsAndUnifiedTemporaryHideRestoreFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openFullTestDB(t)

	bucket := model.StorageBucket{
		ID: "r2-1", Name: "主号", Endpoint: "https://example.r2.cloudflarestorage.com",
		Region: "auto", Bucket: "b1", AccessKeyID: "ak", SecretAccessKey: "sk",
		QuotaBytes: 10 << 30, UsedBytes: 5000, Enabled: true,
	}
	db.Create(&bucket)
	major := model.Major{College: "电气学院", Code: "EE", Name: "电气工程"}
	db.Create(&major)

	author := model.User{Email: "author@test.com", PasswordHash: "x", Nickname: "作者", IsVerified: true, Role: model.RoleUser}
	other := model.User{Email: "other@test.com", PasswordHash: "x", Nickname: "旁观同学", IsVerified: true, Role: model.RoleUser}
	admin := model.User{Email: "admin@test.com", PasswordHash: "x", Nickname: "超管", IsVerified: true, Role: model.RoleAdmin}
	for _, u := range []*model.User{&author, &other, &admin} {
		db.Create(u)
	}

	mat := model.Material{
		Title: "模电复习提纲", MajorID: &major.ID, CourseName: "模拟电子技术", Grade: 2,
		FileName: "analog.docx", FileSize: 5000, FileExt: "docx",
		BucketID: bucket.ID, StorageKey: "materials/analog.docx",
		UploaderID: author.ID, CommentCount: 2, Status: model.MaterialStatusActive,
	}
	db.Create(&mat)

	col := model.Collection{UserID: author.ID, Title: "电工电子精选", Description: "合集", Status: model.CollectionStatusActive}
	db.Create(&col)
	db.Create(&model.CollectionItem{CollectionID: col.ID, MaterialID: mat.ID})

	rootCmt := model.Comment{MaterialID: mat.ID, UserID: author.ID, Content: "主评论内容", ReplyCount: 1, Status: model.CommentStatusActive}
	db.Create(&rootCmt)
	replyCmt := model.Comment{MaterialID: mat.ID, UserID: other.ID, RootID: &rootCmt.ID, ParentID: &rootCmt.ID, Content: "回复内容", Status: model.CommentStatusActive}
	db.Create(&replyCmt)

	cfg := &config.Config{MaxUploadSizeBytes: 100 << 20, DownloadURLTTL: 60 * time.Second}
	matH := NewMaterialHandler(db, cfg, nil)
	colH := NewCollectionHandler(db, matH)
	dynH := NewDynamicHandler(db)
	adminH := NewAdminHandler(db, nil, nil)

	var current *model.User
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if current != nil {
			c.Set(middleware.ContextUserKey, current)
		}
		c.Next()
	})
	r.GET("/materials", matH.List)
	r.GET("/collections/:id", colH.GetPublic)
	r.GET("/dynamics", dynH.List)
	r.GET("/dynamics/:id", dynH.Get)
	r.GET("/my/dynamics", dynH.ListMine)
	r.POST("/dynamics", dynH.Create)
	r.POST("/dynamics/:id/like", dynH.ToggleLike)
	r.POST("/dynamics/:id/comments", dynH.CreateComment)
	r.GET("/dynamics/:id/comments", dynH.ListComments)
	r.POST("/dynamics/:id/report", dynH.Report)
	r.POST("/admin/moderation/hide", middleware.AdminRequired(), adminH.HideContent)
	r.POST("/admin/moderation/restore", middleware.AdminRequired(), adminH.RestoreContent)
	r.POST("/admin/moderation/batch-restore", middleware.AdminRequired(), adminH.BatchRestoreContents)
	r.GET("/admin/moderation/hidden", middleware.AdminRequired(), adminH.ListHiddenContents)
	r.GET("/admin/moderation/logs", middleware.AdminRequired(), adminH.ListModerationLogs)
	r.POST("/admin/buckets/:id/recalculate", middleware.AdminRequired(), adminH.RecalculateBucket)
	r.POST("/admin/reports/:id/resolve", middleware.AdminRequired(), adminH.ResolveReport)
	r.POST("/admin/reports/:id/appeal", middleware.AdminRequired(), adminH.ResolveAppeal)
	r.DELETE("/admin/materials/:id", middleware.AdminRequired(), adminH.DeleteMaterial)

	// 1. Author publishes dynamic attached to active material + other comments on it
	current = &author
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/dynamics", bytes.NewBufferString(fmt.Sprintf(`{"content":"整理好了模电知识点，欢迎讨论","material_id":%d,"tags":["经验分享"]}`, mat.ID)))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create dynamic failed: %d %s", w.Code, w.Body.String())
	}
	var dyn model.DynamicPost
	db.First(&dyn)

	current = &other
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/dynamics/%d/comments", dyn.ID), bytes.NewBufferString(`{"content":"感谢分享！"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create dynamic comment failed: %d %s", w.Code, w.Body.String())
	}
	var dynCmt model.DynamicComment
	db.First(&dynCmt)

	// 2. Admin hides the Material -> public material & collection item count & dynamic material ref react consistently
	current = &admin
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/admin/moderation/hide", bytes.NewBufferString(fmt.Sprintf(`{"target_type":"material","target_id":%d,"reason":"核查内容准确性"}`, mat.ID)))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("hide material failed: %d %s", w.Code, w.Body.String())
	}

	// RecalculateBucket MUST preserve hidden material's bytes
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/admin/buckets/r2-1/recalculate", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"used_bytes":5000`) {
		t.Fatalf("recalculate should preserve hidden material bytes, got %d %s", w.Code, w.Body.String())
	}

	// Dynamic attached material shows material_unavailable=true and hides title
	current = &other
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/dynamics", nil))
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "模电复习提纲") || !strings.Contains(w.Body.String(), `"material_unavailable":true`) {
		t.Fatalf("dynamic should mask hidden material metadata, got %s", w.Body.String())
	}

	// Collection item_count drops to 0 while hidden, but CollectionItem row remains
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/collections/%d", col.ID), nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"item_count":0`) {
		t.Fatalf("collection public view should have 0 active items, got %d %s", w.Code, w.Body.String())
	}

	// 3. Admin hides root comment (reconciling reply+root=2 -> comment_count=0), dynamic comment, dynamic, and collection
	current = &admin
	for _, hideBody := range []string{
		fmt.Sprintf(`{"target_type":"comment","target_id":%d,"reason":"暂存待审"}`, rootCmt.ID),
		fmt.Sprintf(`{"target_type":"dynamic_comment","target_id":%d,"reason":"隐藏动态评论"}`, dynCmt.ID),
		fmt.Sprintf(`{"target_type":"dynamic","target_id":%d,"reason":"临时隐藏动态"}`, dyn.ID),
		fmt.Sprintf(`{"target_type":"collection","target_id":%d,"reason":"临时隐藏合集"}`, col.ID),
	} {
		w = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodPost, "/admin/moderation/hide", bytes.NewBufferString(hideBody))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("hide %s failed: %d %s", hideBody, w.Code, w.Body.String())
		}
	}

	var refreshedMat model.Material
	db.First(&refreshedMat, mat.ID)
	if refreshedMat.CommentCount != 0 {
		t.Fatalf("expected material comment_count=0 when root+reply hidden, got %d", refreshedMat.CommentCount)
	}
	var refreshedDyn model.DynamicPost
	db.First(&refreshedDyn, dyn.ID)
	if refreshedDyn.CommentCount != 0 || refreshedDyn.Status != model.DynamicStatusHidden {
		t.Fatalf("expected hidden dynamic with comment_count=0, got %+v", refreshedDyn)
	}

	// Other user cannot view hidden dynamic or hidden collection; author sees hidden dynamic in /my/dynamics
	current = &other
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/dynamics/%d", dyn.ID), nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("hidden dynamic should 404 for other user, got %d", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/collections/%d", col.ID), nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("hidden collection should 404, got %d", w.Code)
	}
	current = &author
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/my/dynamics", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "临时隐藏动态") {
		t.Fatalf("author /my/dynamics should show hidden reason, got %s", w.Body.String())
	}

	// 4. Admin lists hidden contents -> finds all 5 items
	current = &admin
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/admin/moderation/hidden", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("list hidden contents failed: %d %s", w.Code, w.Body.String())
	}
	var hiddenResp struct {
		Total  int64            `json:"total"`
		Counts map[string]int64 `json:"counts"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &hiddenResp)
	if hiddenResp.Total != 5 || hiddenResp.Counts["material"] != 1 || hiddenResp.Counts["dynamic"] != 1 || hiddenResp.Counts["collection"] != 1 {
		t.Fatalf("unexpected hidden counts: %+v", hiddenResp)
	}

	// 5. Batch restore material, dynamic, collection, comment, dynamic_comment (material & dynamic first so child comments can restore!)
	restoreOrder := fmt.Sprintf(`{"items":[
		{"target_type":"material","target_id":%d},
		{"target_type":"dynamic","target_id":%d},
		{"target_type":"collection","target_id":%d},
		{"target_type":"comment","target_id":%d},
		{"target_type":"dynamic_comment","target_id":%d}
	],"note":"核查无误全部恢复"}`, mat.ID, dyn.ID, col.ID, rootCmt.ID, dynCmt.ID)
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/admin/moderation/batch-restore", bytes.NewBufferString(restoreOrder))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"failed":[]`) {
		t.Fatalf("batch restore failed: %d %s", w.Code, w.Body.String())
	}

	// Verify material comment count, dynamic attached card, collection item count all restored
	db.First(&refreshedMat, mat.ID)
	if refreshedMat.Status != model.MaterialStatusActive || refreshedMat.CommentCount != 2 {
		t.Fatalf("expected restored material active with comment_count=2, got %+v", refreshedMat)
	}
	db.First(&refreshedDyn, dyn.ID)
	if refreshedDyn.Status != model.DynamicStatusActive || refreshedDyn.CommentCount != 1 {
		t.Fatalf("expected restored dynamic active with comment_count=1, got %+v", refreshedDyn)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/dynamics", nil))
	if !strings.Contains(w.Body.String(), "模电复习提纲") || !strings.Contains(w.Body.String(), `"available":true`) {
		t.Fatalf("restored dynamic should re-expose material card, got %s", w.Body.String())
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/collections/%d", col.ID), nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"item_count":1`) {
		t.Fatalf("restored collection should regain item_count=1, got %d %s", w.Code, w.Body.String())
	}

	// 6. Report dynamic -> resolve with hide_target -> appeal approve restores dynamic
	current = &other
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/dynamics/%d/report", dyn.ID), bytes.NewBufferString(`{"reason_type":"misleading","detail":"请复核"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("report dynamic failed: %d %s", w.Code, w.Body.String())
	}
	var rep model.Report
	db.Where("target_type = ?", model.ReportTargetDynamic).First(&rep)

	current = &admin
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/admin/reports/%d/resolve", rep.ID), bytes.NewBufferString(`{"action":"hide_target","admin_note":"暂隐核查"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("resolve dynamic report with hide_target failed: %d %s", w.Code, w.Body.String())
	}
	db.Model(&rep).Updates(map[string]any{"appeal_status": model.AppealStatusPending, "appeal_tag": "误判", "appeal_detail": "已补全说明"})
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/admin/reports/%d/appeal", rep.ID), bytes.NewBufferString(`{"action":"approve","admin_note":"核实恢复"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"restored":true`) {
		t.Fatalf("appeal approve on resolved_hidden should restore dynamic, got %d %s", w.Code, w.Body.String())
	}

	// 7. Moderation logs recorded hide + restore actions
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/admin/moderation/logs", nil))
	var logResp struct {
		Total int64 `json:"total"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &logResp)
	if logResp.Total < 12 {
		t.Fatalf("expected >=12 audit log entries, got %d", logResp.Total)
	}

	// 8. Deleting a hidden material releases StorageBucket.UsedBytes
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/admin/moderation/hide", bytes.NewBufferString(fmt.Sprintf(`{"target_type":"material","target_id":%d,"reason":"准备删除"}`, mat.ID)))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("re-hide material failed: %d", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/admin/materials/%d", mat.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("delete hidden material failed: %d %s", w.Code, w.Body.String())
	}
	var refreshedBucket model.StorageBucket
	db.First(&refreshedBucket, "id = ?", bucket.ID)
	if refreshedBucket.UsedBytes != 0 {
		t.Fatalf("expected bucket used_bytes=0 after deleting hidden material, got %d", refreshedBucket.UsedBytes)
	}
}
