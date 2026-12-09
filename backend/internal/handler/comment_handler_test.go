package handler

import (
	"bytes"
	"fmt"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/moderation"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestValidateCommentContent(t *testing.T) {
	if got, msg := validateCommentContent("  很有用的真题！ "); msg != "" || got != "很有用的真题！" {
		t.Fatalf("unexpected result: got=%q msg=%q", got, msg)
	}
	if _, msg := validateCommentContent("   "); msg == "" {
		t.Fatal("expected error for empty/whitespace comment")
	}
	long := strings.Repeat("猫", 1001)
	if _, msg := validateCommentContent(long); msg == "" {
		t.Fatal("expected error for >1000 rune comment")
	}
}

func TestToCommentDTOIncludesUploaderAndReplyInfo(t *testing.T) {
	rootID := uint(10)
	replyUID := uint(2)
	c := model.Comment{
		ID:            11,
		MaterialID:    5,
		UserID:        2,
		User:          model.User{ID: 2, Nickname: "学长", IsVerified: true},
		RootID:        &rootID,
		ParentID:      &rootID,
		ReplyToUserID: &replyUID,
		ReplyToUser:   &model.User{ID: 3, Nickname: "学妹"},
		Content:       "第二题选 B",
		LikeCount:     8,
		ReplyCount:    0,
		FavoriteCount: 2,
		ShareCount:    1,
	}

	dto := toCommentDTO(&c, 2)
	if !dto.IsUploader {
		t.Fatal("expected IsUploader=true when UserID == uploaderID")
	}
	if dto.ReplyToNickname != "学妹" {
		t.Fatalf("got ReplyToNickname=%q, want 学妹", dto.ReplyToNickname)
	}
	if dto.LikeCount != 8 || dto.FavoriteCount != 2 || dto.ShareCount != 1 {
		t.Fatalf("unexpected counts: %+v", dto)
	}
}

func TestCommentHandlerValidation(t *testing.T) {
	h := NewCommentHandler(nil)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, &model.User{ID: 1, Role: model.RoleUser})
		c.Next()
	})
	r.GET("/materials/:id/comments", h.ListByMaterial)
	r.GET("/comments/:id/replies", h.ListReplies)
	r.POST("/materials/:id/comments", h.Create)
	r.DELETE("/comments/:id", h.Delete)
	r.POST("/comments/:id/like", h.ToggleLike)
	r.POST("/comments/:id/favorite", h.ToggleFavorite)
	r.POST("/comments/:id/share", h.Share)
	r.POST("/comments/:id/report", h.Report)

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"list invalid material id", http.MethodGet, "/materials/abc/comments", ""},
		{"replies invalid comment id", http.MethodGet, "/comments/abc/replies", ""},
		{"create invalid material id", http.MethodPost, "/materials/abc/comments", `{"content":"hi"}`},
		{"create whitespace content", http.MethodPost, "/materials/1/comments", `{"content":"   "}`},
		{"delete invalid id", http.MethodDelete, "/comments/abc", ""},
		{"like invalid id", http.MethodPost, "/comments/abc/like", ""},
		{"favorite invalid id", http.MethodPost, "/comments/abc/favorite", ""},
		{"share invalid id", http.MethodPost, "/comments/abc/share", ""},
		{"report invalid id", http.MethodPost, "/comments/abc/report", `{"reason_type":"spam"}`},
		{"report invalid reason", http.MethodPost, "/comments/1/report", `{"reason_type":"bad_reason"}`},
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

func TestCommentReportAndCascadeDelete(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Major{}, &model.Material{}, &model.Comment{}, &model.Report{}); err != nil {
		t.Fatal(err)
	}

	major := model.Major{College: "计算机学院", Code: "080901", Name: "计算机科学与技术"}
	db.Create(&major)
	u1 := model.User{Email: "u1@qq.com", PasswordHash: "x", Nickname: "作者", Role: model.RoleUser}
	u2 := model.User{Email: "u2@qq.com", PasswordHash: "x", Nickname: "举报人", Role: model.RoleUser}
	db.Create(&u1)
	db.Create(&u2)
	mat := model.Material{
		Title: "测试资料", MajorID: &major.ID, CourseName: "高数", Grade: 1,
		FileName: "a.pdf", FileSize: 100, FileExt: "pdf", BucketID: "r2", StorageKey: "k",
		UploaderID: u1.ID, CommentCount: 2, Status: model.MaterialStatusActive,
	}
	db.Create(&mat)
	rootCmt := model.Comment{MaterialID: mat.ID, UserID: u1.ID, Content: "主评论", ReplyCount: 1, Status: model.CommentStatusActive}
	db.Create(&rootCmt)
	replyCmt := model.Comment{MaterialID: mat.ID, UserID: u1.ID, RootID: &rootCmt.ID, ParentID: &rootCmt.ID, Content: "楼中楼", Status: model.CommentStatusActive}
	db.Create(&replyCmt)

	h := NewCommentHandler(db)
	current := &u2
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, current)
		c.Next()
	})
	r.POST("/comments/:id/report", h.Report)
	r.DELETE("/comments/:id", h.Delete)

	// 1. Report root comment succeeds (201)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/comments/%d/report", rootCmt.ID), bytes.NewBufferString(`{"reason_type":"abuse","detail":"不友善"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("report comment status=%d body=%s", w.Code, w.Body.String())
	}

	// 2. Duplicate pending report returns 409
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/comments/%d/report", rootCmt.ID), bytes.NewBufferString(`{"reason_type":"spam"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("duplicate comment report should be 409, got %d", w.Code)
	}

	// 3. Author deletes root comment -> cascades reply, updates material count to 0, closes pending report
	current = &u1
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/comments/%d", rootCmt.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("delete comment status=%d body=%s", w.Code, w.Body.String())
	}

	var refreshedMat model.Material
	db.First(&refreshedMat, mat.ID)
	if refreshedMat.CommentCount != 0 {
		t.Fatalf("expected material comment_count=0, got %d", refreshedMat.CommentCount)
	}
	var refreshedReply model.Comment
	db.First(&refreshedReply, replyCmt.ID)
	if refreshedReply.Status != model.CommentStatusDeleted {
		t.Fatalf("expected reply cascaded deleted, got %s", refreshedReply.Status)
	}
	var pendingCount int64
	db.Model(&model.Report{}).Where("comment_id = ? AND status = ?", rootCmt.ID, model.ReportStatusPending).Count(&pendingCount)
	if pendingCount != 0 {
		t.Fatal("expected pending comment report closed when comment deleted")
	}
}

func TestVerifiedCommentPermissionAndAutoHideImmuneFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Major{}, &model.Material{}, &model.Comment{}, &model.CommentLike{}, &model.CommentFavorite{}, &model.Report{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	author := model.User{Email: "author@test.com", PasswordHash: "x", Nickname: "作者", IsVerified: true, Role: model.RoleUser}
	unverified := model.User{Email: "unv@test.com", PasswordHash: "x", Nickname: "未认证", IsVerified: false, Role: model.RoleUser}
	r2 := model.User{Email: "r2@test.com", PasswordHash: "x", Nickname: "举报2", IsVerified: true, Role: model.RoleUser}
	r3 := model.User{Email: "r3@test.com", PasswordHash: "x", Nickname: "举报3", IsVerified: true, Role: model.RoleUser}
	admin := model.User{Email: "admin@test.com", PasswordHash: "x", Nickname: "管理员", IsVerified: true, Role: model.RoleAdmin}
	for _, u := range []*model.User{&author, &unverified, &r2, &r3, &admin} {
		db.Create(u)
	}

	major := model.Major{College: "计算机", Code: "CS", Name: "计科"}
	db.Create(&major)
	mat := model.Material{Title: "操作系统", MajorID: &major.ID, CourseName: "OS", FileName: "os.pdf", FileExt: "PDF", BucketID: "b1", StorageKey: "k1", UploaderID: author.ID, Status: model.MaterialStatusActive}
	db.Create(&mat)

	cmtH := NewCommentHandler(db).WithModeration(nil, 3)
	adminH := NewAdminHandler(db, nil, nil)

	var current *model.User
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if current != nil {
			c.Set(middleware.ContextUserKey, current)
		}
		c.Next()
	})
	r.GET("/materials/:id/comments", cmtH.ListByMaterial)
	r.POST("/materials/:id/comments", middleware.VerifiedAndNotBannedComment(), cmtH.Create)
	r.POST("/comments/:id/like", cmtH.ToggleLike)
	r.POST("/comments/:id/report", cmtH.Report)
	r.POST("/admin/reports/:id/resolve", middleware.AdminRequired(), adminH.ResolveReport)

	// 1. Unverified user cannot post comment -> 403
	current = &unverified
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/materials/%d/comments", mat.ID), bytes.NewBufferString(`{"content":"未认证评论"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for unverified commenter, got %d body=%s", w.Code, w.Body.String())
	}

	// 2. Verified author posts comment -> 201
	current = &author
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/materials/%d/comments", mat.ID), bytes.NewBufferString(`{"content":"正常评论"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 for verified commenter, got %d body=%s", w.Code, w.Body.String())
	}

	var cmt model.Comment
	db.First(&cmt)

	// 3. Unverified user can still like and report
	current = &unverified
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, fmt.Sprintf("/comments/%d/like", cmt.ID), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected unverified user able to like, got %d", w.Code)
	}

	for _, reporter := range []*model.User{&unverified, &r2, &r3} {
		current = reporter
		w = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/comments/%d/report", cmt.ID), bytes.NewBufferString(`{"reason_type":"spam"}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusCreated {
			t.Fatalf("report failed for %s: %d %s", reporter.Email, w.Code, w.Body.String())
		}
	}

	// 4. After 3 reports, comment is hidden & only visible to author
	db.First(&cmt, cmt.ID)
	if cmt.Status != model.CommentStatusHidden {
		t.Fatalf("expected comment status=hidden after 3 reports, got %s", cmt.Status)
	}

	// Other user sees 0 comments
	current = &r2
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/materials/%d/comments", mat.ID), nil))
	if strings.Contains(w.Body.String(), "正常评论") {
		t.Fatalf("hidden comment should not be visible to other users: %s", w.Body.String())
	}

	// Author still sees own hidden comment
	current = &author
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/materials/%d/comments", mat.ID), nil))
	if !strings.Contains(w.Body.String(), "正常评论") {
		t.Fatalf("hidden comment should remain visible to author: %s", w.Body.String())
	}

	// 5. Admin dismisses one report -> restores comment and sets AutoHideImmune = true
	var firstRep model.Report
	db.Where("comment_id = ?", cmt.ID).First(&firstRep)
	current = &admin
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/admin/reports/%d/resolve", firstRep.ID), bytes.NewBufferString(`{"action":"dismiss"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("admin dismiss failed: %d %s", w.Code, w.Body.String())
	}

	db.First(&cmt, cmt.ID)
	if cmt.Status != model.CommentStatusActive || !cmt.AutoHideImmune {
		t.Fatalf("expected active & AutoHideImmune=true after dismiss, got status=%s immune=%v", cmt.Status, cmt.AutoHideImmune)
	}

	// 6. Re-reporting by another user does NOT auto-hide again
	r4 := model.User{Email: "r4@test.com", PasswordHash: "x", Nickname: "举报4", IsVerified: true}
	db.Create(&r4)
	current = &r4
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/comments/%d/report", cmt.ID), bytes.NewBufferString(`{"reason_type":"spam"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("re-report failed: %d %s", w.Code, w.Body.String())
	}

	db.First(&cmt, cmt.ID)
	if cmt.Status != model.CommentStatusActive {
		t.Fatalf("expected immune comment to stay active on re-report, got %s", cmt.Status)
	}
}

func TestCommentCreateRequiresResendWhenModerationTimesOut(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Major{}, &model.Material{}, &model.Comment{}); err != nil {
		t.Fatal(err)
	}
	major := model.Major{College: "计算机学院", Code: "080901", Name: "计算机科学与技术"}
	db.Create(&major)
	user := model.User{Email: "u@test.com", PasswordHash: "x", Nickname: "作者", Role: model.RoleUser}
	db.Create(&user)
	mat := model.Material{
		Title: "测试资料", MajorID: &major.ID, CourseName: "高数", Grade: 1,
		FileName: "a.pdf", FileSize: 100, FileExt: "pdf", BucketID: "r2", StorageKey: "k",
		UploaderID: user.ID, Status: model.MaterialStatusActive,
	}
	db.Create(&mat)

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(400 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"flagged\":false,\"reason\":\"\"}"}}]}`))
	}))
	defer slow.Close()

	svc := moderation.NewService(nil, moderation.Config{
		Enabled: true,
		BaseURL: slow.URL + "/v1",
		APIKey:  "test-key",
		Model:   "xing4.1-preview",
		Timeout: 80 * time.Millisecond,
	})

	h := NewCommentHandler(db).WithModeration(svc, 3)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, &user)
		c.Next()
	})
	r.POST("/materials/:id/comments", h.Create)

	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/materials/%d/comments", mat.ID),
		bytes.NewBufferString(`{"content":"正常评论，应该被审核"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "重新发送") {
		t.Fatalf("expected resend hint in error, got %s", w.Body.String())
	}

	var count int64
	db.Model(&model.Comment{}).Where("material_id = ?", mat.ID).Count(&count)
	if count != 0 {
		t.Fatalf("expected no comment persisted on moderation timeout, got %d", count)
	}
}
