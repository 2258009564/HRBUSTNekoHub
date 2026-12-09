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
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func openHandlerTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite memory db failed: %v", err)
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.Major{},
		&model.Course{},
		&model.CourseMajor{},
		&model.StorageBucket{},
		&model.Material{},
		&model.MaterialLike{},
		&model.MaterialFavorite{},
		&model.Collection{},
		&model.CollectionItem{},
	); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}
	return db
}

func TestCatalogListCoursesIncludesGeneralAndAllScope(t *testing.T) {
	db := openHandlerTestDB(t)
	general := model.Major{College: "公共基础与通识", Code: "GENERAL", Name: "公共基础课 / 通识课程"}
	cs := model.Major{College: "计算机学院", Code: "080901", Name: "计算机科学与技术"}
	mech := model.Major{College: "机械学院", Code: "080202", Name: "机械设计制造及其自动化"}
	if err := db.Create(&[]model.Major{general, cs, mech}).Error; err != nil {
		t.Fatal(err)
	}
	db.Where("code = ?", "GENERAL").First(&general)
	db.Where("code = ?", "080901").First(&cs)
	db.Where("code = ?", "080202").First(&mech)

	db.Create(&[]model.Course{
		{MajorID: &general.ID, Grade: 1, Name: "高等数学 A（上）"},
		{MajorID: &cs.ID, Grade: 3, Name: "编译原理"},
		{MajorID: &mech.ID, Grade: 2, Name: "机械原理"},
		{MajorID: &mech.ID, Grade: 1, Name: "高等数学 A（上）"},
	})

	h := NewCatalogHandler(db)
	r := gin.New()
	r.GET("/courses", h.ListCourses)

	// 1) Querying CS grade 1 should include GENERAL course "高等数学 A（上）"
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/courses?major_id=%d&grade=1", cs.ID), nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Items []courseDTO `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Items) != 1 || resp.Items[0].Name != "高等数学 A（上）" {
		t.Fatalf("expected 高等数学 A（上） from GENERAL, got %+v", resp.Items)
	}

	// 2) Searching across all majors with scope=all should find "机械原理" and deduplicate "高等数学"
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/courses?major_id=%d&scope=all&q=原理", cs.ID), nil)
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w2.Code, w2.Body.String())
	}
	var resp2 struct {
		Items []courseDTO `json:"items"`
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &resp2); err != nil {
		t.Fatal(err)
	}
	if len(resp2.Items) != 2 {
		t.Fatalf("expected 2 courses matching 原理 across all majors, got %+v", resp2.Items)
	}
	// CS course should rank ahead of Mech course due to major_id hint
	if resp2.Items[0].Name != "编译原理" {
		t.Fatalf("expected CS course first, got %+v", resp2.Items)
	}

	// 3) only_materials=1 must omit empty preset Course rows and only return courses with active materials
	db.Create(&model.User{Email: "u@test.cn", PasswordHash: "x", Nickname: "学生", MajorID: &cs.ID, Grade: 1, IsVerified: true})
	db.Create(&model.Material{
		Title: "真实上传课件", MajorID: &cs.ID, CourseName: "实际上传课程", Grade: 1,
		FileName: "real.pdf", FileSize: 100, FileExt: "pdf", BucketID: "b1", StorageKey: "k-real",
		UploaderID: 1, Status: model.MaterialStatusActive,
	})
	w3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/courses?major_id=%d&only_materials=1", cs.ID), nil)
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusOK {
		t.Fatalf("only_materials status=%d body=%s", w3.Code, w3.Body.String())
	}
	var resp3 struct {
		Items []courseDTO `json:"items"`
	}
	if err := json.Unmarshal(w3.Body.Bytes(), &resp3); err != nil {
		t.Fatal(err)
	}
	if len(resp3.Items) != 1 || resp3.Items[0].Name != "实际上传课程" {
		t.Fatalf("expected only active material course (no empty presets), got %+v", resp3.Items)
	}
}

func TestSharedCourseCrossMajorAndUploaderMajorDTO(t *testing.T) {
	db := openHandlerTestDB(t)
	general := model.Major{College: "公共基础与通识", Code: "GENERAL", Name: "公共基础课 / 通识课程"}
	cs := model.Major{College: "计算机学院", Code: "080901", Name: "计算机科学与技术"}
	se := model.Major{College: "计算机学院", Code: "080902", Name: "软件工程"}
	law := model.Major{College: "马克思主义学院", Code: "030101K", Name: "法学"}
	db.Create(&[]model.Major{general, cs, se, law})
	db.Where("code = ?", "GENERAL").First(&general)
	db.Where("code = ?", "080901").First(&cs)
	db.Where("code = ?", "080902").First(&se)
	db.Where("code = ?", "030101K").First(&law)

	db.Create(&[]model.Course{
		{MajorID: &general.ID, Grade: 1, Name: "高等数学 A（上）"},
		{MajorID: &cs.ID, Grade: 2, Name: "数据结构"},
		{MajorID: &se.ID, Grade: 2, Name: "数据结构"},
		{MajorID: &law.ID, Grade: 2, Name: "刑法学"},
	})

	uCS := model.User{Email: "cs@test.cn", PasswordHash: "x", Nickname: "计科同学", MajorID: &cs.ID, Grade: 2, IsVerified: true}
	uLaw := model.User{Email: "law@test.cn", PasswordHash: "x", Nickname: "法学同学", MajorID: &law.ID, Grade: 2, IsVerified: true}
	db.Create(&uCS)
	db.Create(&uLaw)

	db.Create(&[]model.Material{
		{
			Title: "计科高数笔记", MajorID: &cs.ID, CourseName: "高等数学 A（上）", Grade: 1,
			FileName: "math.pdf", FileSize: 100, FileExt: "pdf", BucketID: "b1", StorageKey: "k1",
			UploaderID: uCS.ID, Status: model.MaterialStatusActive,
		},
		{
			Title: "计科数据结构讲义", MajorID: &cs.ID, CourseName: "数据结构", Grade: 2,
			FileName: "ds.pdf", FileSize: 100, FileExt: "pdf", BucketID: "b1", StorageKey: "k2",
			UploaderID: uCS.ID, Status: model.MaterialStatusActive,
		},
		{
			Title: "刑法学提纲", MajorID: &law.ID, CourseName: "刑法学", Grade: 2,
			FileName: "law.pdf", FileSize: 100, FileExt: "pdf", BucketID: "b1", StorageKey: "k3",
			UploaderID: uLaw.ID, Status: model.MaterialStatusActive,
		},
	})

	matH := NewMaterialHandler(db, &config.Config{}, nil)
	r := gin.New()
	r.GET("/materials", matH.List)

	// Querying Software Engineering (se.ID) should show CS's 高等数学 (via GENERAL) AND 数据结构 (shared course name),
	// while NOT showing Law's 刑法学.
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/materials?major_id=%d", se.ID), nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var res struct {
		Items []materialPublicDTO `json:"items"`
		Total int64               `json:"total"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Total != 2 || len(res.Items) != 2 {
		t.Fatalf("expected 2 shared materials for SE, got total=%d items=%+v", res.Total, res.Items)
	}
	for _, it := range res.Items {
		if it.UploaderMajorName != "计算机科学与技术" {
			t.Fatalf("expected uploader_major_name=计算机科学与技术, got %q", it.UploaderMajorName)
		}
		if it.CourseName == "刑法学" {
			t.Fatal("unrelated major-only course 刑法学 should not appear")
		}
	}

	// Querying by specific course name returns cross-major files even if major_id param is present
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/materials?major_id=%d&course=%s", se.ID, "数据结构"), nil)
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w2.Code, w2.Body.String())
	}
	var res2 struct {
		Items []materialPublicDTO `json:"items"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &res2)
	if len(res2.Items) != 1 || res2.Items[0].Title != "计科数据结构讲义" {
		t.Fatalf("expected 数据结构 cross-major match, got %+v", res2.Items)
	}
}

func TestCollectionsBatchAndMyLikes(t *testing.T) {
	db := openHandlerTestDB(t)
	cs := model.Major{College: "计算机学院", Code: "080901", Name: "计算机科学与技术"}
	db.Create(&cs)

	u1 := model.User{Email: "u1@test.cn", PasswordHash: "x", Nickname: "作者", MajorID: &cs.ID, Grade: 2, IsVerified: true}
	u2 := model.User{Email: "u2@test.cn", PasswordHash: "x", Nickname: "路人", MajorID: &cs.ID, Grade: 1, IsVerified: true}
	db.Create(&u1)
	db.Create(&u2)

	m1 := model.Material{
		Title: "第一章课件", MajorID: &cs.ID, CourseName: "操作系统", Grade: 3,
		FileName: "ch1.pdf", FileSize: 100, FileExt: "pdf", BucketID: "b1", StorageKey: "k1",
		UploaderID: u1.ID, Status: model.MaterialStatusActive,
	}
	m2 := model.Material{
		Title: "第二章课件", MajorID: &cs.ID, CourseName: "操作系统", Grade: 3,
		FileName: "ch2.pdf", FileSize: 200, FileExt: "pdf", BucketID: "b1", StorageKey: "k2",
		UploaderID: u1.ID, Status: model.MaterialStatusActive,
	}
	mOther := model.Material{
		Title: "他人资料", MajorID: &cs.ID, CourseName: "操作系统", Grade: 3,
		FileName: "other.pdf", FileSize: 300, FileExt: "pdf", BucketID: "b1", StorageKey: "k3",
		UploaderID: u2.ID, Status: model.MaterialStatusActive,
	}
	db.Create(&m1)
	db.Create(&m2)
	db.Create(&mOther)

	matH := NewMaterialHandler(db, &config.Config{}, nil)
	colH := NewCollectionHandler(db, matH)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, &u1)
		c.Next()
	})
	r.POST("/my/collections", colH.Create)
	r.GET("/my/collections", colH.ListMine)
	r.PATCH("/my/collections/:id", colH.Update)
	r.POST("/my/collections/:id/items", colH.AddItems)
	r.POST("/my/collections/:id/items/remove", colH.RemoveItems)
	r.DELETE("/my/collections/:id", colH.Delete)
	r.GET("/collections/:id", colH.GetPublic)
	r.POST("/materials/:id/like", matH.ToggleLike)
	r.GET("/my/likes", matH.ListLikes)

	// Create collection with initial m1
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/my/collections", bytes.NewBufferString(fmt.Sprintf(`{"title":"操作系统课件合集","description":"全套PPT","material_ids":[%d,%d]}`, m1.ID, mOther.ID)))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create collection status=%d body=%s", w.Code, w.Body.String())
	}
	var createResp struct {
		Item collectionDTO `json:"item"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &createResp)
	colID := createResp.Item.ID
	if createResp.Item.ItemCount != 1 || len(createResp.Item.MaterialIDs) != 1 || createResp.Item.MaterialIDs[0] != m1.ID {
		t.Fatalf("expected only user-owned m1 attached, got %+v", createResp.Item)
	}

	// Batch add m1 (duplicate) + m2 (new)
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/my/collections/%d/items", colID), bytes.NewBufferString(fmt.Sprintf(`{"material_ids":[%d,%d]}`, m1.ID, m2.ID)))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("add items status=%d body=%s", w2.Code, w2.Body.String())
	}
	var addResp struct {
		Added   int `json:"added"`
		Skipped int `json:"skipped"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &addResp)
	if addResp.Added != 1 || addResp.Skipped != 1 {
		t.Fatalf("expected added=1 skipped=1, got %+v", addResp)
	}

	// Public get collection should return 2 items
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/collections/%d", colID), nil))
	if w3.Code != http.StatusOK {
		t.Fatalf("get public status=%d body=%s", w3.Code, w3.Body.String())
	}
	var pubResp struct {
		Collection collectionPublicDTO `json:"collection"`
		Items      []materialPublicDTO `json:"items"`
	}
	_ = json.Unmarshal(w3.Body.Bytes(), &pubResp)
	if pubResp.Collection.ItemCount != 2 || len(pubResp.Items) != 2 {
		t.Fatalf("expected 2 public items, got %+v", pubResp)
	}

	// Batch remove m1
	w4 := httptest.NewRecorder()
	req4 := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/my/collections/%d/items/remove", colID), bytes.NewBufferString(fmt.Sprintf(`{"material_ids":[%d]}`, m1.ID)))
	req4.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w4, req4)
	if w4.Code != http.StatusOK {
		t.Fatalf("remove items status=%d body=%s", w4.Code, w4.Body.String())
	}

	// Delete collection must preserve underlying materials
	w5 := httptest.NewRecorder()
	r.ServeHTTP(w5, httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/my/collections/%d", colID), nil))
	if w5.Code != http.StatusOK {
		t.Fatalf("delete collection status=%d body=%s", w5.Code, w5.Body.String())
	}
	var matCount int64
	db.Model(&model.Material{}).Where("id IN ?", []uint{m1.ID, m2.ID}).Count(&matCount)
	if matCount != 2 {
		t.Fatalf("deleting collection must keep materials, count=%d", matCount)
	}

	// Like m2 and list /my/likes
	w6 := httptest.NewRecorder()
	r.ServeHTTP(w6, httptest.NewRequest(http.MethodPost, fmt.Sprintf("/materials/%d/like", m2.ID), nil))
	if w6.Code != http.StatusOK {
		t.Fatalf("like status=%d body=%s", w6.Code, w6.Body.String())
	}
	w7 := httptest.NewRecorder()
	r.ServeHTTP(w7, httptest.NewRequest(http.MethodGet, "/my/likes", nil))
	if w7.Code != http.StatusOK {
		t.Fatalf("my likes status=%d body=%s", w7.Code, w7.Body.String())
	}
	var likesResp struct {
		Items []materialPublicDTO `json:"items"`
	}
	_ = json.Unmarshal(w7.Body.Bytes(), &likesResp)
	if len(likesResp.Items) != 1 || likesResp.Items[0].ID != m2.ID || !likesResp.Items[0].LikedByMe {
		t.Fatalf("expected m2 in /my/likes, got %+v", likesResp.Items)
	}
}

func TestCourseSharingUploadAndZeroDuplicateLinking(t *testing.T) {
	db := openHandlerTestDB(t)

	// Stub S3 server so PresignUpload + ConfirmUpload (HeadObject) run end-to-end.
	s3Stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1024")
		w.WriteHeader(http.StatusOK)
	}))
	defer s3Stub.Close()

	if err := db.Create(&model.StorageBucket{
		ID: "b-test", Name: "测试桶", Endpoint: s3Stub.URL, Region: "us-east-1", Bucket: "bucket",
		AccessKeyID: "ak", SecretAccessKey: "sk", ForcePathStyle: true, QuotaBytes: 1024 * 1024 * 10, Enabled: true,
	}).Error; err != nil {
		t.Fatal(err)
	}

	general := model.Major{College: "公共基础与通识", Code: "GENERAL", Name: "公共基础课 / 通识课程"}
	cs := model.Major{College: "计算机学院", Code: "080901", Name: "计算机科学与技术"}
	se := model.Major{College: "计算机学院", Code: "080902", Name: "软件工程"}
	net := model.Major{College: "计算机学院", Code: "080903", Name: "网络工程"}
	law := model.Major{College: "马克思主义学院", Code: "030101K", Name: "法学"}
	db.Create(&[]model.Major{general, cs, se, net, law})
	db.Where("code = ?", "GENERAL").First(&general)
	db.Where("code = ?", "080901").First(&cs)
	db.Where("code = ?", "080902").First(&se)
	db.Where("code = ?", "080903").First(&net)
	db.Where("code = ?", "030101K").First(&law)

	uCS := model.User{Email: "cs2@test.cn", PasswordHash: "x", Nickname: "计科A", MajorID: &cs.ID, Grade: 2, IsVerified: true, Role: model.RoleUser}
	uSE := model.User{Email: "se2@test.cn", PasswordHash: "x", Nickname: "软工B", MajorID: &se.ID, Grade: 2, IsVerified: true, Role: model.RoleUser}
	uOther := model.User{Email: "other@test.cn", PasswordHash: "x", Nickname: "路人C", MajorID: &net.ID, Grade: 2, IsVerified: true, Role: model.RoleUser}
	db.Create(&uCS)
	db.Create(&uSE)
	db.Create(&uOther)

	activeUser := &uCS
	catH := NewCatalogHandler(db)
	matH := NewMaterialHandler(db, &config.Config{MaxUploadSizeBytes: 10 * 1024 * 1024}, s3util.NewPool(db))

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, activeUser)
		c.Next()
	})
	r.GET("/courses", catH.ListCourses)
	r.POST("/courses", catH.CreateCourse)
	r.POST("/courses/link-majors", catH.LinkCourseMajors)
	r.DELETE("/courses/:id/majors/:majorId", catH.UnlinkCourseMajor)
	r.GET("/materials", matH.List)
	r.POST("/materials/presign-upload", matH.PresignUpload)
	r.POST("/materials/:id/confirm", matH.ConfirmUpload)

	upload := func(payload map[string]any) uint {
		raw, _ := json.Marshal(payload)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/materials/presign-upload", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("presign status=%d body=%s", w.Code, w.Body.String())
		}
		var pRes struct {
			MaterialID uint `json:"material_id"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &pRes)
		w2 := httptest.NewRecorder()
		r.ServeHTTP(w2, httptest.NewRequest(http.MethodPost, fmt.Sprintf("/materials/%d/confirm", pRes.MaterialID), nil))
		if w2.Code != http.StatusOK {
			t.Fatalf("confirm status=%d body=%s", w2.Code, w2.Body.String())
		}
		return pRes.MaterialID
	}

	// 1) CS uploads "数据结构" and shares it with SE (without SE uploading anything!)
	upload(map[string]any{
		"major_id":         cs.ID,
		"course_name":      "数据结构",
		"grade":            2,
		"file_name":        "ds-notes.pdf",
		"file_size":        1024,
		"share_scope":      "shared",
		"shared_major_ids": []uint{se.ID},
	})

	// SE should immediately see "数据结构" in only_materials=1 course chips AND in /materials!
	wCoursesSE := httptest.NewRecorder()
	r.ServeHTTP(wCoursesSE, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/courses?major_id=%d&only_materials=1", se.ID), nil))
	if wCoursesSE.Code != http.StatusOK {
		t.Fatalf("se courses status=%d body=%s", wCoursesSE.Code, wCoursesSE.Body.String())
	}
	var cRespSE struct {
		Items []courseDTO `json:"items"`
	}
	_ = json.Unmarshal(wCoursesSE.Body.Bytes(), &cRespSE)
	if len(cRespSE.Items) != 1 || cRespSE.Items[0].Name != "数据结构" || cRespSE.Items[0].ShareScope != model.CourseShareShared || cRespSE.Items[0].MaterialCount != 1 {
		t.Fatalf("expected SE to see shared 数据结构 with count=1, got %+v", cRespSE.Items)
	}

	wMatsSE := httptest.NewRecorder()
	r.ServeHTTP(wMatsSE, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/materials?major_id=%d", se.ID), nil))
	var mRespSE struct {
		Items []materialPublicDTO `json:"items"`
	}
	_ = json.Unmarshal(wMatsSE.Body.Bytes(), &mRespSE)
	if len(mRespSE.Items) != 1 || mRespSE.Items[0].Title != "ds-notes" {
		t.Fatalf("expected SE to see ds-notes material, got %+v", mRespSE.Items)
	}

	// Unrelated Law major must NOT see "数据结构".
	wMatsLaw := httptest.NewRecorder()
	r.ServeHTTP(wMatsLaw, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/materials?major_id=%d", law.ID), nil))
	var mRespLaw struct {
		Items []materialPublicDTO `json:"items"`
	}
	_ = json.Unmarshal(wMatsLaw.Body.Bytes(), &mRespLaw)
	if len(mRespLaw.Items) != 0 {
		t.Fatalf("expected Law not to see CS/SE 数据结构, got %+v", mRespLaw.Items)
	}

	// 2) Later single-major upload by NetEng to "数据结构" must merge additively without stripping SE's link!
	activeUser = &uOther
	upload(map[string]any{
		"major_id":    net.ID,
		"course_name": "数据结构",
		"grade":       2,
		"file_name":   "ds-net.pdf",
		"file_size":   1024,
		"share_scope": "major",
	})
	wMatsSE2 := httptest.NewRecorder()
	r.ServeHTTP(wMatsSE2, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/materials?major_id=%d", se.ID), nil))
	var mRespSE2 struct {
		Items []materialPublicDTO `json:"items"`
	}
	_ = json.Unmarshal(wMatsSE2.Body.Bytes(), &mRespSE2)
	if len(mRespSE2.Items) != 2 {
		t.Fatalf("expected SE to still see all 2 shared materials after NetEng upload, got %d", len(mRespSE2.Items))
	}

	// 3) Upload under share_scope="all" makes course immediately visible to Law (even in only_materials=1!)
	activeUser = &uCS
	upload(map[string]any{
		"major_id":    cs.ID,
		"course_name": "高等数学 A（上）",
		"grade":       1,
		"file_name":   "math.pdf",
		"file_size":   1024,
		"share_scope": "all",
	})
	wCoursesLaw := httptest.NewRecorder()
	r.ServeHTTP(wCoursesLaw, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/courses?major_id=%d&only_materials=1", law.ID), nil))
	var cRespLaw struct {
		Items []courseDTO `json:"items"`
	}
	_ = json.Unmarshal(wCoursesLaw.Body.Bytes(), &cRespLaw)
	if len(cRespLaw.Items) != 1 || cRespLaw.Items[0].Name != "高等数学 A（上）" || cRespLaw.Items[0].ShareScope != model.CourseShareAll {
		t.Fatalf("expected Law to see school-wide 高等数学 in only_materials=1, got %+v", cRespLaw.Items)
	}

	// 4) Zero-upload linking of a legacy material-only course (CourseID == nil) via course_name
	db.Create(&model.Material{
		Title: "运筹学课件", MajorID: &cs.ID, CourseName: "运筹学", Grade: 3,
		FileName: "or.pdf", FileSize: 512, FileExt: "pdf", BucketID: "b-test", StorageKey: "k-or",
		UploaderID: uCS.ID, Status: model.MaterialStatusActive,
	})
	activeUser = &uSE
	linkBody, _ := json.Marshal(map[string]any{
		"course_name":      "运筹学",
		"shared_major_ids": []uint{se.ID},
	})
	wLink := httptest.NewRecorder()
	reqLink := httptest.NewRequest(http.MethodPost, "/courses/link-majors", bytes.NewReader(linkBody))
	reqLink.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wLink, reqLink)
	if wLink.Code != http.StatusOK {
		t.Fatalf("link-majors status=%d body=%s", wLink.Code, wLink.Body.String())
	}
	var linkResp struct {
		Item courseDTO `json:"item"`
	}
	_ = json.Unmarshal(wLink.Body.Bytes(), &linkResp)
	if linkResp.Item.ID == 0 || linkResp.Item.ShareScope != model.CourseShareShared {
		t.Fatalf("expected created Course with shared scope, got %+v", linkResp.Item)
	}
	wMatsOR := httptest.NewRecorder()
	r.ServeHTTP(wMatsOR, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/materials?major_id=%d&q=运筹学", se.ID), nil))
	var mRespOR struct {
		Items []materialPublicDTO `json:"items"`
	}
	_ = json.Unmarshal(wMatsOR.Body.Bytes(), &mRespOR)
	if len(mRespOR.Items) != 1 || mRespOR.Items[0].Title != "运筹学课件" {
		t.Fatalf("expected SE to see 运筹学课件 after zero-upload link, got %+v", mRespOR.Items)
	}

	// 5) UnlinkCourseMajor permission boundary: unrelated uOther gets 403; creator uSE succeeds & reverts scope to major
	activeUser = &uOther
	wUnlinkForbid := httptest.NewRecorder()
	r.ServeHTTP(wUnlinkForbid, httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/courses/%d/majors/%d", linkResp.Item.ID, se.ID), nil))
	if wUnlinkForbid.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when non-creator unlinks, got %d (%s)", wUnlinkForbid.Code, wUnlinkForbid.Body.String())
	}

	activeUser = &uSE
	wUnlinkOK := httptest.NewRecorder()
	r.ServeHTTP(wUnlinkOK, httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/courses/%d/majors/%d", linkResp.Item.ID, se.ID), nil))
	if wUnlinkOK.Code != http.StatusOK {
		t.Fatalf("expected 200 when link creator unlinks, got %d (%s)", wUnlinkOK.Code, wUnlinkOK.Body.String())
	}
	var reloadedOR model.Course
	db.First(&reloadedOR, linkResp.Item.ID)
	if reloadedOR.ShareScope != model.CourseShareMajor {
		t.Fatalf("expected share_scope reverted to major after unlinking only extra major, got %q", reloadedOR.ShareScope)
	}
}

func TestMajorCategoryAndPublicCollections(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Major{}, &model.Course{}, &model.CourseMajor{}, &model.Material{}, &model.Collection{}, &model.CollectionItem{}, &model.MaterialLike{}, &model.MaterialFavorite{}); err != nil {
		t.Fatal(err)
	}

	major := model.Major{College: "计算机学院", Code: "CS", Name: "计算机科学与技术"}
	db.Create(&major)
	u1 := model.User{Email: "u1@test.cn", PasswordHash: "x", Nickname: "Alice", IsVerified: true}
	u2 := model.User{Email: "u2@test.cn", PasswordHash: "x", Nickname: "Bob", IsVerified: true}
	db.Create(&u1)
	db.Create(&u2)

	courseMat := model.Material{
		Category: model.MaterialCategoryCourse, Title: "操作系统课件", MajorID: &major.ID, CourseName: "操作系统", Grade: 2,
		FileName: "os.pdf", FileSize: 100, FileExt: "pdf", BucketID: "b1", StorageKey: "k1", UploaderID: u1.ID, Status: model.MaterialStatusActive,
	}
	majorMat := model.Material{
		Category: model.MaterialCategoryMajor, Title: "408王道笔记", MajorID: nil, CourseName: "", Grade: 0,
		FileName: "408.pdf", FileSize: 200, FileExt: "pdf", BucketID: "b1", StorageKey: "k2", UploaderID: u2.ID, Status: model.MaterialStatusActive,
	}
	db.Create(&courseMat)
	db.Create(&majorMat)

	cfg := &config.Config{}
	matH := NewMaterialHandler(db, cfg, nil)
	colH := NewCollectionHandler(db, matH)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	var activeUser *model.User = &u1
	r.Use(func(c *gin.Context) {
		if activeUser != nil {
			c.Set(middleware.ContextUserKey, activeUser)
		}
		c.Next()
	})
	r.GET("/major-collections", colH.ListPublicMajorCollections)
	r.POST("/major-collections", colH.CreatePublicMajorCollection)
	r.GET("/my/collections", colH.ListMine)
	r.POST("/my/collections", colH.Create)
	r.GET("/materials", matH.List)
	r.POST("/materials/presign-upload", matH.PresignUpload)

	// 1) Create public collection and verify dedup on same title
	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodPost, "/major-collections", bytes.NewBufferString(`{"title":"408 考研精讲","description":"公共合集"}`))
	req1.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusCreated {
		t.Fatalf("create public collection status=%d body=%s", w1.Code, w1.Body.String())
	}
	var pubRes1 struct {
		Existed bool          `json:"existed"`
		Item    collectionDTO `json:"item"`
	}
	_ = json.Unmarshal(w1.Body.Bytes(), &pubRes1)
	if pubRes1.Existed || pubRes1.Item.Scope != model.CollectionScopePublic {
		t.Fatalf("unexpected public collection response: %+v", pubRes1)
	}

	activeUser = &u2
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/major-collections", bytes.NewBufferString(`{"title":"408 考研精讲"}`))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("dedup public collection status=%d body=%s", w2.Code, w2.Body.String())
	}
	var pubRes2 struct {
		Existed bool          `json:"existed"`
		Item    collectionDTO `json:"item"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &pubRes2)
	if !pubRes2.Existed || pubRes2.Item.ID != pubRes1.Item.ID {
		t.Fatalf("expected existed=true with same id=%d, got %+v", pubRes1.Item.ID, pubRes2)
	}

	// 2) Personal /my/collections must not include public collections
	activeUser = &u1
	wMine := httptest.NewRecorder()
	r.ServeHTTP(wMine, httptest.NewRequest(http.MethodGet, "/my/collections", nil))
	if wMine.Code != http.StatusOK {
		t.Fatalf("my collections status=%d", wMine.Code)
	}
	var mineResp struct {
		Items []collectionDTO `json:"items"`
	}
	_ = json.Unmarshal(wMine.Body.Bytes(), &mineResp)
	if len(mineResp.Items) != 0 {
		t.Fatalf("expected 0 personal collections, got %+v", mineResp.Items)
	}

	// 3) Create a personal collection and verify major-category presign rejects it
	wPers := httptest.NewRecorder()
	reqPers := httptest.NewRequest(http.MethodPost, "/my/collections", bytes.NewBufferString(`{"title":"我的私人合集"}`))
	reqPers.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wPers, reqPers)
	if wPers.Code != http.StatusCreated {
		t.Fatalf("create personal collection status=%d", wPers.Code)
	}
	var persRes struct {
		Item collectionDTO `json:"item"`
	}
	_ = json.Unmarshal(wPers.Body.Bytes(), &persRes)

	wBadMajorNoCol := httptest.NewRecorder()
	r.ServeHTTP(wBadMajorNoCol, httptest.NewRequest(http.MethodPost, "/materials/presign-upload", bytes.NewBufferString(`{"category":"major","file_name":"a.pdf","file_size":100}`)))
	if wBadMajorNoCol.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when major upload missing collection_id, got %d", wBadMajorNoCol.Code)
	}

	wBadMajorPersCol := httptest.NewRecorder()
	r.ServeHTTP(wBadMajorPersCol, httptest.NewRequest(http.MethodPost, "/materials/presign-upload", bytes.NewBufferString(fmt.Sprintf(`{"category":"major","collection_id":%d,"file_name":"a.pdf","file_size":100}`, persRes.Item.ID))))
	if wBadMajorPersCol.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when major upload uses personal collection, got %d", wBadMajorPersCol.Code)
	}

	// 4) GET /materials?category=course vs category=major strict separation
	wCourse := httptest.NewRecorder()
	r.ServeHTTP(wCourse, httptest.NewRequest(http.MethodGet, "/materials?category=course", nil))
	var courseList struct {
		Items []materialPublicDTO `json:"items"`
	}
	_ = json.Unmarshal(wCourse.Body.Bytes(), &courseList)
	if len(courseList.Items) != 1 || courseList.Items[0].ID != courseMat.ID {
		t.Fatalf("expected only courseMat, got %+v", courseList.Items)
	}

	wMajor := httptest.NewRecorder()
	r.ServeHTTP(wMajor, httptest.NewRequest(http.MethodGet, "/materials?category=major", nil))
	var majorList struct {
		Items []materialPublicDTO `json:"items"`
	}
	_ = json.Unmarshal(wMajor.Body.Bytes(), &majorList)
	if len(majorList.Items) != 1 || majorList.Items[0].ID != majorMat.ID {
		t.Fatalf("expected only majorMat, got %+v", majorList.Items)
	}
}
