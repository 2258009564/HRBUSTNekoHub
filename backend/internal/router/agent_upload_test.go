package router

import (
	"log/slog"
	"encoding/json"
	"fmt"
	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/pkg/jwtutil"
	"hrbust-nekohub/internal/pkg/s3util"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestAgentUploadRoutes(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.AgentUploadKey{},
		&model.Major{},
		&model.Course{},
		&model.CourseMajor{},
		&model.StorageBucket{},
		&model.Material{},
		&model.MaterialLike{},
		&model.MaterialFavorite{},
		&model.MaterialOutdatedFeedback{},
		&model.Collection{},
		&model.CollectionItem{},
		&model.Report{},
		&model.ModerationLog{},
	); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{JWTSecret: "test-secret", MaxUploadSizeBytes: 1024}
	router := New(db, cfg, nil, s3util.NewPool(db), slog.Default())

	save := func(value any) {
		t.Helper()
		if err := db.Create(value).Error; err != nil {
			t.Fatal(err)
		}
	}
	session := func(user model.User) string {
		t.Helper()
		token, err := jwtutil.Generate(cfg.JWTSecret, user.ID, user.Role, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	request := func(method, path, token, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: status %d, want %d; body %s", method, path, w.Code, status, w.Body)
		}
		return w
	}
	const keyPath = "/api/auth/agent-upload-key"
	const agentPath = "/api/agent/uploads"
	issue := func(login string) string {
		t.Helper()
		w := request(http.MethodPost, keyPath, login, "", http.StatusCreated)
		var result struct {
			Token     string    `json:"token"`
			ExpiresAt time.Time `json:"expires_at"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(result.Token, "nh_up_") ||
			time.Until(result.ExpiresAt) > 30*time.Minute || time.Until(result.ExpiresAt) < 29*time.Minute ||
			w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("expected an uncached, 30-minute upload key")
		}
		return result.Token
	}

	admin := model.User{Email: "admin@example.com", Nickname: "管理员", Role: model.RoleAdmin, IsVerified: true}
	other := model.User{Email: "other@example.com", Nickname: "学生"}
	save(&admin)
	save(&other)
	login := session(admin)
	request(http.MethodPost, keyPath, "", "", http.StatusUnauthorized)
	request(http.MethodPost, keyPath, session(other), "", http.StatusForbidden)
	request(http.MethodPost, agentPath+"/presign", login, "", http.StatusUnauthorized)
	request(http.MethodPost, agentPath+"/presign", "", "", http.StatusUnauthorized)
	request(http.MethodPost, agentPath+"/1/confirm", "", "", http.StatusUnauthorized)

	key := issue(login)
	replacement := issue(login)
	request(http.MethodGet, agentPath+"/limits", key, "", http.StatusUnauthorized)
	status := request(http.MethodGet, keyPath, login, "", http.StatusOK)
	if strings.Contains(status.Body.String(), replacement) || strings.Contains(status.Body.String(), "\"expires_at\":null") {
		t.Fatal("status should disclose the expiration without the key")
	}
	var record model.AgentUploadKey
	if err := db.First(&record, admin.ID).Error; err != nil {
		t.Fatal(err)
	}
	if len(record.TokenHash) != 64 || record.TokenHash == replacement {
		t.Fatal("expected only a hash to be stored")
	}
	request(http.MethodGet, agentPath+"/limits", replacement, "", http.StatusOK)
	request(http.MethodGet, "/api/auth/me", replacement, "", http.StatusUnauthorized)
	request(http.MethodDelete, keyPath, replacement, "", http.StatusUnauthorized)
	request(http.MethodPost, "/api/materials/presign-upload", replacement, "", http.StatusUnauthorized)

	major := model.Major{Name: "通识", College: "公共基础", Code: "GENERAL"}
	bucket := model.StorageBucket{
		ID: "test", Endpoint: "https://storage.example.com", Bucket: "test",
		AccessKeyID: "test-key", SecretAccessKey: "test-secret", QuotaBytes: 4096,
	}
	save(&major)
	save(&bucket)
	body := `{"major_id":1,"course_name":"高等数学","grade":0,"file_name":"notes.pdf","file_size":512,"content_type":"application/pdf"}`
	presign := request(http.MethodPost, agentPath+"/presign", replacement, body, http.StatusOK)
	var upload struct {
		MaterialID uint        `json:"material_id"`
		URL        string      `json:"upload_url"`
		Headers    http.Header `json:"upload_headers"`
	}
	if err := json.Unmarshal(presign.Body.Bytes(), &upload); err != nil {
		t.Fatal(err)
	}
	signed, err := url.Parse(upload.URL)
	if err != nil {
		t.Fatal(err)
	}
	headers := strings.Split(signed.Query().Get("X-Amz-SignedHeaders"), ";")
	if upload.Headers.Get("If-None-Match") != "*" || !slices.Contains(headers, "if-none-match") ||
		upload.Headers.Get("Content-Length") != "512" || !slices.Contains(headers, "content-length") {
		t.Fatalf("upload should bind length and allow only the first PUT: %v, %v", upload.Headers, headers)
	}
	var material model.Material
	if err := db.First(&material, upload.MaterialID).Error; err != nil {
		t.Fatal(err)
	}
	if material.Status != model.MaterialStatusPending || material.Grade != 0 || material.UploaderID != admin.ID ||
		material.CourseName != "高等数学" || material.FileExt != "pdf" {
		t.Fatal("expected a pending general-education PDF owned by the key's account")
	}

	computing := model.Major{Code: "CS", Name: "计算机科学与技术", College: "计算机学院"}
	save(&computing)
	course := model.Course{MajorID: &computing.ID, Grade: 2, Name: "操作系统"}
	save(&course)
	secondBody := fmt.Sprintf(`{"major_id":%d,"course_id":%d,"course_name":"操作系统","grade":2,"file_name":"lab.txt","file_size":256,"content_type":"text/plain"}`,
		computing.ID, course.ID)
	second := request(http.MethodPost, agentPath+"/presign", replacement, secondBody, http.StatusOK)
	var secondUpload struct {
		MaterialID uint `json:"material_id"`
	}
	if err := json.Unmarshal(second.Body.Bytes(), &secondUpload); err != nil {
		t.Fatal(err)
	}
	var lab model.Material
	if err := db.First(&lab, secondUpload.MaterialID).Error; err != nil {
		t.Fatal(err)
	}
	if lab.ID == material.ID || lab.StorageKey == material.StorageKey || lab.MajorID == nil || *lab.MajorID != computing.ID ||
		lab.CourseID == nil || *lab.CourseID != course.ID || lab.CourseName != course.Name ||
		lab.Grade != course.Grade || lab.FileExt != "txt" || lab.Status != model.MaterialStatusPending {
		t.Fatal("expected a separate plain-text material in its own course")
	}
	confirmPath := fmt.Sprintf("%s/%d/confirm", agentPath, material.ID)
	if err := db.Model(&material).Update("status", model.MaterialStatusActive).Error; err != nil {
		t.Fatal(err)
	}
	request(http.MethodPost, confirmPath, replacement, "", http.StatusOK)
	foreign := model.Material{
		ID: 100, Title: "其他人的资料", MajorID: &major.ID, CourseName: "数据结构", FileName: "other.zip",
		FileExt: "zip", BucketID: bucket.ID, StorageKey: "other.zip", UploaderID: other.ID,
	}
	save(&foreign)
	request(http.MethodPost, agentPath+"/100/confirm", replacement, "", http.StatusForbidden)

	setUser := func(field string, value bool) {
		t.Helper()
		if err := db.Model(&admin).Update(field, value).Error; err != nil {
			t.Fatal(err)
		}
	}
	setUser("is_verified", false)
	request(http.MethodGet, agentPath+"/limits", replacement, "", http.StatusForbidden)
	request(http.MethodPost, confirmPath, replacement, "", http.StatusForbidden)
	setUser("is_verified", true)
	setUser("is_banned", true)
	request(http.MethodPost, agentPath+"/presign", replacement, body, http.StatusForbidden)
	request(http.MethodPost, keyPath, login, "", http.StatusForbidden)
	request(http.MethodDelete, keyPath, login, "", http.StatusNoContent)
	request(http.MethodGet, agentPath+"/limits", replacement, "", http.StatusUnauthorized)
	setUser("is_banned", false)
	expired := issue(login)
	if err := db.Model(&model.AgentUploadKey{}).Where("user_id = ?", admin.ID).
		Update("expires_at", time.Now().UTC().Add(-time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	request(http.MethodGet, agentPath+"/limits", expired, "", http.StatusUnauthorized)
}

func TestAgentUploadMinePatchAndDeleteClosedLoop(t *testing.T) {
	s3Stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", "512")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer s3Stub.Close()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.AgentUploadKey{},
		&model.Major{},
		&model.Course{},
		&model.CourseMajor{},
		&model.StorageBucket{},
		&model.Material{},
		&model.MaterialLike{},
		&model.MaterialFavorite{},
		&model.MaterialOutdatedFeedback{},
		&model.Collection{},
		&model.CollectionItem{},
		&model.Report{},
		&model.ModerationLog{},
	); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{JWTSecret: "test-secret", MaxUploadSizeBytes: 4096}
	router := New(db, cfg, nil, s3util.NewPool(db), slog.Default())

	save := func(v any) {
		t.Helper()
		if err := db.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}
	reqJSON := func(method, path, token, body string, wantStatus int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != wantStatus {
			t.Fatalf("%s %s: status %d, want %d; body %s", method, path, w.Code, wantStatus, w.Body.String())
		}
		return w
	}

	admin := model.User{Email: "admin@example.com", Nickname: "管理员", Role: model.RoleAdmin, IsVerified: true}
	other := model.User{Email: "other@example.com", Nickname: "其他同学", Role: model.RoleUser, IsVerified: true}
	save(&admin)
	save(&other)

	cs := model.Major{College: "计算机学院", Code: "080901", Name: "计算机科学与技术"}
	se := model.Major{College: "计算机学院", Code: "080902", Name: "软件工程"}
	save(&cs)
	save(&se)
	bucket := model.StorageBucket{
		ID: "b-agent", Name: "Agent桶", Endpoint: s3Stub.URL, Region: "auto", Bucket: "bkt",
		AccessKeyID: "ak", SecretAccessKey: "sk", ForcePathStyle: true, QuotaBytes: 4096,
	}
	save(&bucket)

	loginToken, err := jwtutil.Generate(cfg.JWTSecret, admin.ID, admin.Role, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	wKey := reqJSON(http.MethodPost, "/api/auth/agent-upload-key", loginToken, "", http.StatusCreated)
	var keyRes struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(wKey.Body.Bytes(), &keyRes)
	agentKey := keyRes.Token

	// Create public major collection via Agent endpoint
	wPubCol := reqJSON(http.MethodPost, "/api/agent/uploads/collections", agentKey, `{"title":"408 专题"}`, http.StatusCreated)
	var pubColRes struct {
		Item struct {
			ID uint `json:"id"`
		} `json:"item"`
	}
	_ = json.Unmarshal(wPubCol.Body.Bytes(), &pubColRes)

	// Presign + Confirm one upload by admin's agent key
	presignBody := fmt.Sprintf(`{"major_id":%d,"course_name":"操作系统","grade":3,"title":"OS旧标题","file_name":"os.pdf","file_size":512,"content_type":"application/pdf"}`, cs.ID)
	wPre := reqJSON(http.MethodPost, "/api/agent/uploads/presign", agentKey, presignBody, http.StatusOK)
	var preRes struct {
		MaterialID uint `json:"material_id"`
	}
	_ = json.Unmarshal(wPre.Body.Bytes(), &preRes)

	// Foreign material owned by other user (even though key belongs to RoleAdmin!)
	foreign := model.Material{
		Title: "他人资料", MajorID: &cs.ID, CourseName: "数据结构", Grade: 2,
		FileName: "other.pdf", FileSize: 256, FileExt: "pdf",
		BucketID: bucket.ID, StorageKey: "other.pdf", UploaderID: other.ID, Status: model.MaterialStatusActive,
	}
	save(&foreign)

	// Pending material cannot be patched via agent PATCH
	reqJSON(http.MethodPatch, fmt.Sprintf("/api/agent/uploads/%d", preRes.MaterialID), agentKey, `{"title":"未确认不可改"}`, http.StatusBadRequest)

	// Confirm the upload -> becomes active and increments bucket used_bytes
	reqJSON(http.MethodPost, fmt.Sprintf("/api/agent/uploads/%d/confirm", preRes.MaterialID), agentKey, "", http.StatusOK)

	// 1. GET /api/agent/uploads/mine returns only own materials, and blocks JWT login token
	reqJSON(http.MethodGet, "/api/agent/uploads/mine", loginToken, "", http.StatusUnauthorized)
	wMine := reqJSON(http.MethodGet, "/api/agent/uploads/mine", agentKey, "", http.StatusOK)
	var mineRes struct {
		Items []struct {
			ID         uint   `json:"id"`
			Title      string `json:"title"`
			CourseName string `json:"course_name"`
			Grade      int    `json:"grade"`
		} `json:"items"`
	}
	_ = json.Unmarshal(wMine.Body.Bytes(), &mineRes)
	if len(mineRes.Items) != 1 || mineRes.Items[0].ID != preRes.MaterialID || mineRes.Items[0].Title != "OS旧标题" {
		t.Fatalf("unexpected /mine response: %+v", mineRes.Items)
	}

	// 2. PATCH /api/agent/uploads/:id edits metadata in-place, forbids touching foreign material even for admin key
	reqJSON(http.MethodPatch, fmt.Sprintf("/api/agent/uploads/%d", foreign.ID), agentKey, `{"title":"越权"}`, http.StatusForbidden)
	patchBody := fmt.Sprintf(`{"title":"OS修正标题","major_id":%d,"grade":2,"course_name":"操作系统","share_scope":"shared","shared_major_ids":[%d],"tags":["学长笔记","真题"]}`, se.ID, se.ID)
	wPatch := reqJSON(http.MethodPatch, fmt.Sprintf("/api/agent/uploads/%d", preRes.MaterialID), agentKey, patchBody, http.StatusOK)
	var patchRes struct {
		Item struct {
			ID         uint     `json:"id"`
			Title      string   `json:"title"`
			MajorID    *uint    `json:"major_id"`
			CourseID   *uint    `json:"course_id"`
			Grade      int      `json:"grade"`
			Tags       []string `json:"tags"`
			FileName   string   `json:"file_name"`
			StorageKey string   `json:"storage_key"`
		} `json:"item"`
	}
	_ = json.Unmarshal(wPatch.Body.Bytes(), &patchRes)
	if patchRes.Item.Title != "OS修正标题" || patchRes.Item.MajorID == nil || *patchRes.Item.MajorID != se.ID ||
		patchRes.Item.Grade != 2 || patchRes.Item.CourseID == nil || len(patchRes.Item.Tags) != 2 {
		t.Fatalf("unexpected agent patch item: %+v", patchRes.Item)
	}

	// Switch to major category and back via agent PATCH
	reqJSON(http.MethodPatch, fmt.Sprintf("/api/agent/uploads/%d", preRes.MaterialID), agentKey, fmt.Sprintf(`{"category":"major","collection_id":%d}`, pubColRes.Item.ID), http.StatusOK)

	// 3. DELETE /api/agent/uploads/:id forbids deleting foreign material even for admin key, deletes own & reclaims quota
	reqJSON(http.MethodDelete, fmt.Sprintf("/api/agent/uploads/%d", foreign.ID), agentKey, "", http.StatusForbidden)
	reqJSON(http.MethodDelete, fmt.Sprintf("/api/agent/uploads/%d", preRes.MaterialID), agentKey, "", http.StatusOK)

	var bReload model.StorageBucket
	db.First(&bReload, "id = ?", bucket.ID)
	if bReload.UsedBytes != 0 {
		t.Fatalf("expected bucket used_bytes reclaimed to 0, got %d", bReload.UsedBytes)
	}
	wMineAfter := reqJSON(http.MethodGet, "/api/agent/uploads/mine", agentKey, "", http.StatusOK)
	var mineAfter struct {
		Items []struct {
			ID uint `json:"id"`
		} `json:"items"`
	}
	_ = json.Unmarshal(wMineAfter.Body.Bytes(), &mineAfter)
	if len(mineAfter.Items) != 0 {
		t.Fatalf("expected 0 items in /mine after delete, got %+v", mineAfter.Items)
	}
	reqJSON(http.MethodPatch, fmt.Sprintf("/api/agent/uploads/%d", preRes.MaterialID), agentKey, `{"title":"已删"}`, http.StatusBadRequest)
}
