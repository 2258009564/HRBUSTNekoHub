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
)

func TestCatalogHandlerValidation(t *testing.T) {
	h := NewCatalogHandler(nil)
	r := gin.New()
	r.POST("/majors", h.CreateMajor)
	r.POST("/courses", h.CreateCourse)
	r.POST("/courses/link-majors", h.LinkCourseMajors)
	r.DELETE("/courses/:id/majors/:majorId", h.UnlinkCourseMajor)

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"create major whitespace college", http.MethodPost, "/majors", `{"college":"   ","name":"软件工程"}`},
		{"create major short name", http.MethodPost, "/majors", `{"college":"计算机学院","name":"A"}`},
		{"create course short name", http.MethodPost, "/courses", `{"name":"A","grade":1}`},
		{"create course invalid grade", http.MethodPost, "/courses", `{"name":"高等数学","grade":5}`},
		{"create course invalid share_scope", http.MethodPost, "/courses", `{"name":"高等数学","grade":1,"share_scope":"universe"}`},
		{"link courses missing target", http.MethodPost, "/courses/link-majors", `{"shared_major_ids":[1]}`},
		{"link courses invalid share_scope", http.MethodPost, "/courses/link-majors", `{"course_name":"高数","share_scope":"bad"}`},
		{"link courses empty majors when shared", http.MethodPost, "/courses/link-majors", `{"course_name":"高数","share_scope":"shared","shared_major_ids":[]}`},
		{"unlink invalid course id", http.MethodDelete, "/courses/abc/majors/1", ""},
		{"unlink invalid major id", http.MethodDelete, "/courses/1/majors/abc", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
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

func TestCourseMajorGradeOverridesAcrossCatalogAndMaterials(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openFullTestDB(t)

	s3Stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "512")
		w.WriteHeader(http.StatusOK)
	}))
	defer s3Stub.Close()

	db.Create(&model.StorageBucket{
		ID: "b-grade", Name: "Bucket", Endpoint: s3Stub.URL, Region: "auto", Bucket: "bkt",
		AccessKeyID: "ak", SecretAccessKey: "sk", ForcePathStyle: true, QuotaBytes: 10 << 20, Enabled: true,
	})

	general := model.Major{College: "公共基础与通识", Code: "GENERAL", Name: "公共基础课 / 通识课程"}
	cs := model.Major{College: "计算机学院", Code: "080901", Name: "计算机科学与技术"}
	se := model.Major{College: "计算机学院", Code: "080902", Name: "软件工程"}
	ai := model.Major{College: "电气与电子工程学院", Code: "080717T", Name: "人工智能"}
	db.Create(&[]model.Major{general, cs, se, ai})
	db.Where("code = ?", "GENERAL").First(&general)
	db.Where("code = ?", "080901").First(&cs)
	db.Where("code = ?", "080902").First(&se)
	db.Where("code = ?", "080717T").First(&ai)

	// Preset school-wide course marked Grade 3 (大三), and CS-major course marked Grade 3
	netCourse := model.Course{MajorID: &general.ID, Grade: 3, Name: "计算机网络", ShareScope: model.CourseShareAll}
	compilerCourse := model.Course{MajorID: &cs.ID, Grade: 3, Name: "编译原理", ShareScope: model.CourseShareShared}
	db.Create(&netCourse)
	db.Create(&compilerCourse)

	uCS := model.User{Email: "cs-g@test.cn", PasswordHash: "x", Nickname: "计科", MajorID: &cs.ID, Grade: 3, IsVerified: true, Role: model.RoleUser}
	uAI := model.User{Email: "ai-g@test.cn", PasswordHash: "x", Nickname: "智科", MajorID: &ai.ID, Grade: 2, IsVerified: true, Role: model.RoleUser}
	adm := model.User{Email: "adm-g@test.cn", PasswordHash: "x", Nickname: "管理员", IsVerified: true, Role: model.RoleAdmin}
	db.Create(&uCS)
	db.Create(&uAI)
	db.Create(&adm)

	// Active material uploaded under CS at Grade 3 for 计算机网络
	db.Create(&model.Material{
		Category: model.MaterialCategoryCourse, Title: "计网大三讲义", MajorID: &cs.ID, CourseID: &netCourse.ID,
		CourseName: "计算机网络", Grade: 3, FileName: "net.pdf", FileSize: 512, FileExt: "pdf",
		BucketID: "b-grade", StorageKey: "k-net", UploaderID: uCS.ID, Status: model.MaterialStatusActive,
	})

	catH := NewCatalogHandler(db)
	matH := NewMaterialHandler(db, &config.Config{MaxUploadSizeBytes: 10 << 20}, s3util.NewPool(db))
	adminH := NewAdminHandler(db, nil, nil)

	current := &uCS
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, current)
		c.Next()
	})
	r.GET("/courses", catH.ListCourses)
	r.POST("/courses/link-majors", catH.LinkCourseMajors)
	r.GET("/materials", matH.List)
	r.POST("/materials/presign-upload", matH.PresignUpload)
	r.POST("/materials/:id/confirm", matH.ConfirmUpload)
	r.PUT("/admin/courses/:id/sharing", adminH.UpdateCourseSharing)

	// 1. SE links 计算机网络 with explicit grade=2 override
	linkBody, _ := json.Marshal(map[string]any{
		"course_id":        netCourse.ID,
		"shared_major_ids": []uint{se.ID},
		"grade":            2,
	})
	wLink := httptest.NewRecorder()
	reqLink := httptest.NewRequest(http.MethodPost, "/courses/link-majors", bytes.NewReader(linkBody))
	reqLink.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wLink, reqLink)
	if wLink.Code != http.StatusOK {
		t.Fatalf("link-majors failed: %d %s", wLink.Code, wLink.Body.String())
	}

	var cm model.CourseMajor
	if err := db.Where("course_id = ? AND major_id = ?", netCourse.ID, se.ID).First(&cm).Error; err != nil {
		t.Fatalf("expected CourseMajor created: %v", err)
	}
	if cm.Grade != 2 {
		t.Fatalf("expected CourseMajor.Grade=2, got %d", cm.Grade)
	}

	// 2. ListCourses for SE grade=2 (both all and only_materials=1) sees 计算机网络 with dto.Grade == 2; grade=3 must NOT see it
	for _, q := range []string{
		fmt.Sprintf("/courses?major_id=%d&grade=2", se.ID),
		fmt.Sprintf("/courses?major_id=%d&grade=2&only_materials=1", se.ID),
		fmt.Sprintf("/courses?major_id=%d", se.ID),
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, q, nil))
		var resp struct {
			Items []courseDTO `json:"items"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if len(resp.Items) != 1 || resp.Items[0].Name != "计算机网络" || resp.Items[0].Grade != 2 {
			t.Fatalf("query %s expected 计算机网络 with Grade=2, got %+v", q, resp.Items)
		}
	}
	for _, q := range []string{
		fmt.Sprintf("/courses?major_id=%d&grade=3", se.ID),
		fmt.Sprintf("/courses?major_id=%d&grade=3&only_materials=1", se.ID),
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, q, nil))
		var resp struct {
			Items []courseDTO `json:"items"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if len(resp.Items) != 0 {
			t.Fatalf("query %s expected 0 courses when overridden to grade 2, got %+v", q, resp.Items)
		}
	}

	// 3. MaterialHandler.List must match catalog visibility: SE grade=2 shows CS's grade-3 material; SE grade=3 hides it; CS grade=3 shows it
	for _, q := range []string{
		fmt.Sprintf("/materials?major_id=%d&grade=2", se.ID),
		fmt.Sprintf("/materials?major_id=%d&course=计算机网络&grade=2", se.ID),
		"/materials?course=计算机网络&grade=2",
		fmt.Sprintf("/materials?major_id=%d&grade=3", cs.ID),
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, q, nil))
		var resp struct {
			Items []materialPublicDTO `json:"items"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if len(resp.Items) != 1 || resp.Items[0].Title != "计网大三讲义" {
			t.Fatalf("materials query %s expected 计网大三讲义, got %+v", q, resp.Items)
		}
	}
	for _, q := range []string{
		fmt.Sprintf("/materials?major_id=%d&grade=3", se.ID),
		fmt.Sprintf("/materials?major_id=%d&course=计算机网络&grade=3", se.ID),
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, q, nil))
		var resp struct {
			Items []materialPublicDTO `json:"items"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if len(resp.Items) != 0 {
			t.Fatalf("materials query %s expected empty after SE grade=2 override, got %+v", q, resp.Items)
		}
	}

	// 4. Updating existing CourseMajor.Grade via LinkCourseMajors: explicit grade=1 updates it; omitted grade preserves it
	updLinkBody, _ := json.Marshal(map[string]any{
		"course_id":        netCourse.ID,
		"shared_major_ids": []uint{se.ID},
		"grade":            1,
	})
	wUpd := httptest.NewRecorder()
	reqUpd := httptest.NewRequest(http.MethodPost, "/courses/link-majors", bytes.NewReader(updLinkBody))
	reqUpd.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wUpd, reqUpd)
	if wUpd.Code != http.StatusOK {
		t.Fatalf("update link grade failed: %d %s", wUpd.Code, wUpd.Body.String())
	}
	db.Where("course_id = ? AND major_id = ?", netCourse.ID, se.ID).First(&cm)
	if cm.Grade != 1 {
		t.Fatalf("expected updated CourseMajor.Grade=1, got %d", cm.Grade)
	}

	keepLinkBody, _ := json.Marshal(map[string]any{
		"course_id":        netCourse.ID,
		"shared_major_ids": []uint{se.ID},
	})
	wKeep := httptest.NewRecorder()
	reqKeep := httptest.NewRequest(http.MethodPost, "/courses/link-majors", bytes.NewReader(keepLinkBody))
	reqKeep.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wKeep, reqKeep)
	if wKeep.Code != http.StatusOK {
		t.Fatalf("re-link without grade failed: %d %s", wKeep.Code, wKeep.Body.String())
	}
	db.Where("course_id = ? AND major_id = ?", netCourse.ID, se.ID).First(&cm)
	if cm.Grade != 1 {
		t.Fatalf("omitting grade should preserve existing CourseMajor.Grade=1, got %d", cm.Grade)
	}

	// 5. Upload Presign + Confirm writes material.Grade into CourseMajor.Grade for non-primary major
	current = &uAI
	upPayload, _ := json.Marshal(map[string]any{
		"major_id":    ai.ID,
		"course_id":   compilerCourse.ID,
		"course_name": "编译原理",
		"grade":       2,
		"file_name":   "compiler.pdf",
		"file_size":   512,
	})
	wPre := httptest.NewRecorder()
	reqPre := httptest.NewRequest(http.MethodPost, "/materials/presign-upload", bytes.NewReader(upPayload))
	reqPre.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wPre, reqPre)
	if wPre.Code != http.StatusOK {
		t.Fatalf("presign failed: %d %s", wPre.Code, wPre.Body.String())
	}
	var preRes struct {
		MaterialID uint `json:"material_id"`
	}
	_ = json.Unmarshal(wPre.Body.Bytes(), &preRes)
	wConf := httptest.NewRecorder()
	r.ServeHTTP(wConf, httptest.NewRequest(http.MethodPost, fmt.Sprintf("/materials/%d/confirm", preRes.MaterialID), nil))
	if wConf.Code != http.StatusOK {
		t.Fatalf("confirm failed: %d %s", wConf.Code, wConf.Body.String())
	}
	var compilerCM model.CourseMajor
	if err := db.Where("course_id = ? AND major_id = ?", compilerCourse.ID, ai.ID).First(&compilerCM).Error; err != nil {
		t.Fatalf("expected CourseMajor for AI on 编译原理: %v", err)
	}
	if compilerCM.Grade != 2 {
		t.Fatalf("expected upload confirm to write CourseMajor.Grade=2, got %d", compilerCM.Grade)
	}

	// 6. Admin UpdateCourseSharing supports major_grades & preserves existing per-major grades
	current = &adm
	admBody, _ := json.Marshal(map[string]any{
		"share_scope":      "shared",
		"shared_major_ids": []uint{cs.ID, se.ID, ai.ID},
		"major_grades":     map[uint]int{se.ID: 2},
	})
	wAdm := httptest.NewRecorder()
	reqAdm := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/admin/courses/%d/sharing", compilerCourse.ID), bytes.NewReader(admBody))
	reqAdm.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wAdm, reqAdm)
	if wAdm.Code != http.StatusOK {
		t.Fatalf("admin update sharing failed: %d %s", wAdm.Code, wAdm.Body.String())
	}
	// Now save again without major_grades -> SE's Grade=2 and AI's Grade=2 should both be preserved!
	admBody2, _ := json.Marshal(map[string]any{
		"share_scope":      "shared",
		"shared_major_ids": []uint{cs.ID, se.ID, ai.ID},
	})
	wAdm2 := httptest.NewRecorder()
	reqAdm2 := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/admin/courses/%d/sharing", compilerCourse.ID), bytes.NewReader(admBody2))
	reqAdm2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wAdm2, reqAdm2)
	if wAdm2.Code != http.StatusOK {
		t.Fatalf("admin update sharing preserve failed: %d %s", wAdm2.Code, wAdm2.Body.String())
	}
	var seCM, aiCM model.CourseMajor
	db.Where("course_id = ? AND major_id = ?", compilerCourse.ID, se.ID).First(&seCM)
	db.Where("course_id = ? AND major_id = ?", compilerCourse.ID, ai.ID).First(&aiCM)
	if seCM.Grade != 2 || aiCM.Grade != 2 {
		t.Fatalf("expected preserved SE grade=2 and AI grade=2, got se=%d ai=%d", seCM.Grade, aiCM.Grade)
	}

	// 7. Admin UpdateCourseSharing with share_scope="all" and major_grades persists per-major override on school-wide course
	admAllBody, _ := json.Marshal(map[string]any{
		"share_scope":  "all",
		"major_grades": map[uint]int{se.ID: 1},
	})
	wAdmAll := httptest.NewRecorder()
	reqAdmAll := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/admin/courses/%d/sharing", netCourse.ID), bytes.NewReader(admAllBody))
	reqAdmAll.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wAdmAll, reqAdmAll)
	if wAdmAll.Code != http.StatusOK {
		t.Fatalf("admin update sharing all+major_grades failed: %d %s", wAdmAll.Code, wAdmAll.Body.String())
	}
	var netSE model.CourseMajor
	if err := db.Where("course_id = ? AND major_id = ?", netCourse.ID, se.ID).First(&netSE).Error; err != nil || netSE.Grade != 1 {
		t.Fatalf("expected school-wide course SE override grade=1, got err=%v cm=%+v", err, netSE)
	}

	// 8. Generic course (Course.Grade == 0) filters materials by materials.grade without cross-grade leakage
	peCourse := model.Course{MajorID: &general.ID, Grade: 0, Name: "大学体育", ShareScope: model.CourseShareAll}
	db.Create(&peCourse)
	db.Create(&model.Material{
		Category: model.MaterialCategoryCourse, Title: "大一太极拳", MajorID: &cs.ID, CourseID: &peCourse.ID,
		CourseName: "大学体育", Grade: 1, FileName: "pe1.pdf", FileSize: 100, FileExt: "pdf",
		BucketID: "b-grade", StorageKey: "k-pe1", UploaderID: uCS.ID, Status: model.MaterialStatusActive,
	})
	db.Create(&model.Material{
		Category: model.MaterialCategoryCourse, Title: "大二羽毛球", MajorID: &cs.ID, CourseID: &peCourse.ID,
		CourseName: "大学体育", Grade: 2, FileName: "pe2.pdf", FileSize: 100, FileExt: "pdf",
		BucketID: "b-grade", StorageKey: "k-pe2", UploaderID: uCS.ID, Status: model.MaterialStatusActive,
	})
	wPE1 := httptest.NewRecorder()
	r.ServeHTTP(wPE1, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/materials?major_id=%d&grade=1", cs.ID), nil))
	var peRes1 struct {
		Items []materialPublicDTO `json:"items"`
	}
	_ = json.Unmarshal(wPE1.Body.Bytes(), &peRes1)
	if len(peRes1.Items) != 1 || peRes1.Items[0].Title != "大一太极拳" {
		t.Fatalf("expected only 大一太极拳 for CS grade 1, got %+v", peRes1.Items)
	}
}
