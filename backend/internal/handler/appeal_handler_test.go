package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestUnverifiedUserCommentAndReportAppealFlow(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Major{}, &model.Material{}, &model.Comment{}, &model.Report{}); err != nil {
		t.Fatal(err)
	}

	major := model.Major{College: "计算机学院", Code: "080901", Name: "计算机科学与技术"}
	db.Create(&major)
	unverifiedAuthor := model.User{Email: "new@qq.com", PasswordHash: "x", Nickname: "未认证同学", Role: model.RoleUser, IsVerified: false, IsBanned: false}
	reporter := model.User{Email: "rep@qq.com", PasswordHash: "x", Nickname: "举报同学", Role: model.RoleUser, IsVerified: true, IsBanned: false}
	adminUser := model.User{Email: "adm@qq.com", PasswordHash: "x", Nickname: "管理员", Role: model.RoleAdmin, IsVerified: true, IsBanned: false}
	db.Create(&unverifiedAuthor)
	db.Create(&reporter)
	db.Create(&adminUser)

	mat := model.Material{
		Title: "高数复习提纲", MajorID: &major.ID, CourseName: "高等数学", Grade: 1,
		FileName: "m.pdf", FileSize: 100, FileExt: "pdf", BucketID: "b1", StorageKey: "k1",
		UploaderID: unverifiedAuthor.ID, Status: model.MaterialStatusActive,
	}
	db.Create(&mat)

	cmtH := NewCommentHandler(db)
	matH := NewMaterialHandler(db, nil, nil)
	appealH := NewAppealHandler(db)
	adminH := NewAdminHandler(db, nil, nil)

	current := &unverifiedAuthor
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, current)
		c.Next()
	})
	commenters := r.Group("")
	commenters.Use(middleware.NotBanned())
	{
		commenters.POST("/materials/:id/comments", cmtH.Create)
	}
	r.POST("/materials/:id/report", matH.Report)
	r.POST("/comments/:id/report", cmtH.Report)
	r.GET("/my/reports", appealH.ListMyReports)
	r.POST("/my/reports/:id/appeal", appealH.SubmitAppeal)
	r.GET("/admin/reports", adminH.ListReports)
	r.POST("/admin/reports/:id/resolve", adminH.ResolveReport)
	r.POST("/admin/reports/:id/appeal", adminH.ResolveAppeal)

	// 1. Unverified (non-banned) user can post a comment
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/materials/%d/comments", mat.ID), bytes.NewBufferString(`{"content":"未认证也可以发表实用评价"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected unverified user comment 201, got %d (%s)", w.Code, w.Body.String())
	}
	var cmtCreated struct {
		Item commentDTO `json:"item"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &cmtCreated); err != nil {
		t.Fatal(err)
	}

	// 2. Another user reports both the material and the comment
	current = &reporter
	for _, target := range []struct {
		url  string
		body string
	}{
		{fmt.Sprintf("/materials/%d/report", mat.ID), `{"reason_type":"mismatch","detail":"怀疑放错课程"}`},
		{fmt.Sprintf("/comments/%d/report", cmtCreated.Item.ID), `{"reason_type":"misleading","detail":"表述疑似有误"}`},
	} {
		wRep := httptest.NewRecorder()
		reqRep := httptest.NewRequest(http.MethodPost, target.url, bytes.NewBufferString(target.body))
		reqRep.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(wRep, reqRep)
		if wRep.Code != http.StatusCreated {
			t.Fatalf("report %s status=%d body=%s", target.url, wRep.Code, wRep.Body.String())
		}
	}

	// 3. Author views both reports under /my/reports and submits appeal on comment report
	current = &unverifiedAuthor
	wList := httptest.NewRecorder()
	r.ServeHTTP(wList, httptest.NewRequest(http.MethodGet, "/my/reports", nil))
	if wList.Code != http.StatusOK {
		t.Fatalf("my/reports status=%d body=%s", wList.Code, wList.Body.String())
	}
	var myReps struct {
		Items []struct {
			ID         uint   `json:"id"`
			TargetType string `json:"target_type"`
		} `json:"items"`
	}
	if err := json.Unmarshal(wList.Body.Bytes(), &myReps); err != nil {
		t.Fatal(err)
	}
	if len(myReps.Items) != 2 {
		t.Fatalf("expected 2 reports targeting author, got %+v", myReps.Items)
	}

	var cmtReportID uint
	for _, it := range myReps.Items {
		if it.TargetType == model.ReportTargetComment {
			cmtReportID = it.ID
		}
	}
	wApp := httptest.NewRecorder()
	reqApp := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/my/reports/%d/appeal", cmtReportID), bytes.NewBufferString(`{"appeal_tag":"内容合规无误","appeal_detail":"已核对教材例题步骤，内容真实无误导"}`))
	reqApp.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wApp, reqApp)
	if wApp.Code != http.StatusOK {
		t.Fatalf("submit appeal status=%d body=%s", wApp.Code, wApp.Body.String())
	}

	// 4. Admin sees appeal_tag & appeal_detail in /admin/reports
	current = &adminUser
	wAdm := httptest.NewRecorder()
	r.ServeHTTP(wAdm, httptest.NewRequest(http.MethodGet, "/admin/reports?appeal_status=pending", nil))
	if wAdm.Code != http.StatusOK {
		t.Fatalf("admin reports status=%d body=%s", wAdm.Code, wAdm.Body.String())
	}
	var admReps struct {
		Items []struct {
			ID           uint   `json:"id"`
			AppealTag    string `json:"appeal_tag"`
			AppealDetail string `json:"appeal_detail"`
			AppealStatus string `json:"appeal_status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(wAdm.Body.Bytes(), &admReps); err != nil {
		t.Fatal(err)
	}
	if len(admReps.Items) != 1 || admReps.Items[0].AppealTag != "内容合规无误" || admReps.Items[0].AppealStatus != model.AppealStatusPending {
		t.Fatalf("expected pending appeal details in admin view, got %+v", admReps.Items)
	}

	// 5. Admin first deletes comment, then author re-appeals (not allowed once rejected) vs test approve appeal restoring comment
	// Let's test approve appeal directly from resolved_deleted: simulate post-deletion appeal
	var cmtRep model.Report
	db.First(&cmtRep, cmtReportID)
	db.Model(&model.Comment{}).Where("id = ?", cmtCreated.Item.ID).Update("status", model.CommentStatusDeleted)
	db.Model(&model.Material{}).Where("id = ?", mat.ID).Update("comment_count", 0)
	db.Model(&cmtRep).Updates(map[string]any{"status": model.ReportStatusResolvedDeleted, "appeal_status": model.AppealStatusPending})

	wResApp := httptest.NewRecorder()
	reqResApp := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/admin/reports/%d/appeal", cmtReportID), bytes.NewBufferString(`{"action":"approve","admin_note":"复核确认无误，予以恢复"}`))
	reqResApp.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wResApp, reqResApp)
	if wResApp.Code != http.StatusOK {
		t.Fatalf("resolve appeal approve status=%d body=%s", wResApp.Code, wResApp.Body.String())
	}

	var restoredCmt model.Comment
	db.First(&restoredCmt, cmtCreated.Item.ID)
	var restoredMat model.Material
	db.First(&restoredMat, mat.ID)
	if restoredCmt.Status != model.CommentStatusActive || restoredMat.CommentCount != 1 {
		t.Fatalf("expected comment restored & count=1, got status=%s count=%d", restoredCmt.Status, restoredMat.CommentCount)
	}
}
