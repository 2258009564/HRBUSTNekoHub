package handler

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/moderation"
	"hrbust-nekohub/internal/verification"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestValidateNickname(t *testing.T) {
	if got, msg := validateNickname("  理工猫娘  "); msg != "" || got != "理工猫娘" {
		t.Fatalf("unexpected result: got=%q msg=%q", got, msg)
	}
	if _, msg := validateNickname("a"); msg == "" {
		t.Fatal("expected error for too short nickname")
	}
}

func TestUserDTOIncludesAcademicFields(t *testing.T) {
	mid := uint(29)
	u := model.User{
		ID:       7,
		Email:    "stu@hrbust.edu.cn",
		Nickname: "测试同学",
		MajorID:  &mid,
		Major: &model.Major{
			ID:      29,
			College: "计算机科学与技术学院",
			Name:    "软件工程",
		},
		Grade: 2,
		Role:  model.RoleUser,
	}

	dto := userDTO(&u)
	if dto["college"] != "计算机科学与技术学院" {
		t.Fatalf("got college=%v", dto["college"])
	}
	if dto["major_name"] != "软件工程" {
		t.Fatalf("got major_name=%v", dto["major_name"])
	}
	if dto["grade"] != 2 {
		t.Fatalf("got grade=%v", dto["grade"])
	}

	h := "aabbcc"
	verified := model.User{
		ID:                 9,
		Email:              "v@b.c",
		Nickname:           "已认证",
		Role:               model.RoleUser,
		IsVerified:         true,
		StudentIDHash:      &h,
		VerificationMethod: model.VerificationMethodEduEmail,
	}
	vDTO := userDTO(&verified)
	if vDTO["student_id_bound"] != true || vDTO["verification_method"] != model.VerificationMethodEduEmail {
		t.Fatalf("unexpected verified fields: %v", vDTO)
	}
	if _, leaked := vDTO["student_id_hash"]; leaked {
		t.Fatal("userDTO must never expose student_id_hash")
	}
	if verified.AvatarURL() != "" || vDTO["avatar_url"] != "" {
		t.Fatalf("expected empty avatar_url when AvatarKey is unset")
	}

	now := time.Unix(1700000000, 0)
	withAvatar := model.User{
		ID:              12,
		AvatarBucketID:  "default",
		AvatarKey:       "avatars/12/test.png",
		AvatarUpdatedAt: &now,
	}
	if got := withAvatar.AvatarURL(); got != "/api/users/12/avatar?v=1700000000" {
		t.Fatalf("got avatar_url=%q", got)
	}
	if vDTO["needs_privacy_consent"] != true || vDTO["privacy_policy_required_version"] != model.CurrentPrivacyPolicyVersion {
		t.Fatalf("expected needs_privacy_consent=true for unset privacy version, got %v", vDTO["needs_privacy_consent"])
	}

	agreedUser := model.User{
		ID:                   15,
		PrivacyPolicyVersion: model.CurrentPrivacyPolicyVersion,
		PrivacyAgreedAt:      &now,
	}
	aDTO := userDTO(&agreedUser)
	if aDTO["needs_privacy_consent"] != false || aDTO["privacy_policy_version"] != model.CurrentPrivacyPolicyVersion {
		t.Fatalf("expected needs_privacy_consent=false after consent, got %v", aDTO["needs_privacy_consent"])
	}
}

func TestToMaterialPublicDTOIncludesStatus(t *testing.T) {
	mid := uint(1)
	m := model.Material{
		ID:         12,
		Title:      "高数期中",
		MajorID:    &mid,
		Major:      &model.Major{College: "理学院", Name: "信息与计算科学"},
		CourseName: "高等数学",
		Grade:      1,
		FileName:   "exam.pdf",
		FileSize:   1024,
		FileExt:    "pdf",
		UploaderID: 3,
		Uploader:   model.User{Nickname: "Alice"},
		Status:     model.MaterialStatusPending,
	}
	dto := toMaterialPublicDTO(&m)
	if dto.Status != model.MaterialStatusPending {
		t.Fatalf("got status=%q, want %q", dto.Status, model.MaterialStatusPending)
	}
}

func TestGenerate6DigitCodeAndHashCode(t *testing.T) {
	re := regexp.MustCompile(`^\d{6}$`)
	for i := 0; i < 20; i++ {
		code, err := verification.Generate6DigitCode()
		if err != nil {
			t.Fatalf("Generate6DigitCode failed: %v", err)
		}
		if !re.MatchString(code) {
			t.Fatalf("invalid 6-digit code: %q", code)
		}
	}

	h1 := verification.HashCode("a@hrbust.edu.cn", "123456")
	h2 := verification.HashCode("a@hrbust.edu.cn", "123456")
	h3 := verification.HashCode("b@hrbust.edu.cn", "123456")
	if h1 != h2 {
		t.Fatal("HashCode should be deterministic")
	}
	if h1 == h3 {
		t.Fatal("HashCode should bind to key")
	}
}

func TestAuthHandlerValidation(t *testing.T) {
	h := NewAuthHandler(nil, nil, nil, nil)
	r := gin.New()
	r.POST("/send-code", h.SendCode)
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)
	r.POST("/login/code", h.LoginWithCode)
	r.POST("/password/reset", h.ResetPassword)
	r.POST("/avatar/presign", h.PresignAvatarUpload)

	cases := []struct {
		name string
		path string
		body string
	}{
		{"send-code invalid email", "/send-code", `{"email":"not-an-email"}`},
		{"send-code empty", "/send-code", `{}`},
		{"register invalid email", "/register", `{"email":"bad","code":"123456","password":"password123","confirm_password":"password123","nickname":"猫娘","major_id":1,"grade":1}`},
		{"register short password", "/register", `{"email":"a@b.com","code":"123456","password":"123","confirm_password":"123","nickname":"猫娘","major_id":1,"grade":1}`},
		{"register password mismatch", "/register", `{"email":"a@b.com","code":"123456","password":"password123","confirm_password":"password456","nickname":"猫娘","major_id":1,"grade":1}`},
		{"register missing confirm_password", "/register", `{"email":"a@b.com","code":"123456","password":"password123","nickname":"猫娘","major_id":1,"grade":1}`},
		{"register short nickname", "/register", `{"email":"a@b.com","code":"123456","password":"password123","confirm_password":"password123","nickname":"a","major_id":1,"grade":1}`},
		{"register invalid grade", "/register", `{"email":"a@b.com","code":"123456","password":"password123","confirm_password":"password123","nickname":"猫娘","major_id":1,"grade":5}`},
		{"login missing password", "/login", `{"email":"a@b.com"}`},
		{"login code invalid length", "/login/code", `{"email":"a@b.com","code":"123"}`},
		{"reset password mismatch", "/password/reset", `{"email":"a@b.com","code":"123456","new_password":"password123","confirm_password":"password456"}`},
		{"reset password short", "/password/reset", `{"email":"a@b.com","code":"123456","new_password":"123","confirm_password":"123"}`},
		{"avatar presign too large", "/avatar/presign", `{"file_name":"a.png","file_size":9999999}`},
		{"avatar presign bad ext", "/avatar/presign", `{"file_name":"a.gif","file_size":1024}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body=%s)", w.Code, w.Body.String())
			}
		})
	}
}

func TestComputeIncentiveBadge(t *testing.T) {
	if b := computeIncentiveBadge(0, 0, 0); b.Level != "newcomer" {
		t.Fatalf("expected newcomer, got %+v", b)
	}
	if b := computeIncentiveBadge(2, 5, 1); b.Level != "helper" {
		t.Fatalf("expected helper, got %+v", b)
	}
	if b := computeIncentiveBadge(6, 10, 5); b.Level != "prolific" {
		t.Fatalf("expected prolific, got %+v", b)
	}
	if b := computeIncentiveBadge(15, 0, 0); b.Level != "luminary" {
		t.Fatalf("expected luminary, got %+v", b)
	}
}

func signClientAssertionForTest(t *testing.T, priv ed25519.PrivateKey, claims map[string]any) string {
	t.Helper()
	headerBytes, _ := json.Marshal(map[string]string{"alg": "EdDSA", "typ": "JWT"})
	claimsBytes, _ := json.Marshal(claims)
	input := base64.RawURLEncoding.EncodeToString(headerBytes) + "." + base64.RawURLEncoding.EncodeToString(claimsBytes)
	sig := ed25519.Sign(priv, []byte(input))
	return input + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestBetterHRBUSTDetectAndQuickLogin(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Major{}); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key failed: %v", err)
	}
	salt := "test-salt-secret"
	hash, err := verification.HashStudentID(salt, "2023010001")
	if err != nil {
		t.Fatalf("HashStudentID failed: %v", err)
	}

	user := model.User{
		Email:              "neko@example.com",
		PasswordHash:       "x",
		Nickname:           "软工猫猫",
		Role:               model.RoleUser,
		IsVerified:         true,
		StudentIDHash:      &hash,
		VerificationMethod: model.VerificationMethodSSO,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user failed: %v", err)
	}

	cfg := &config.Config{
		JWTSecret:               "jwt-test-secret",
		StudentIDHashSalt:       salt,
		BetterHRBUSTPublicKey:   base64.StdEncoding.EncodeToString(pub),
		BetterHRBUSTExpectedAud: "hrbust-nekohub",
	}
	verifySvc := verification.NewService(db, salt, nil)
	verifySvc.ConfigureSSO(cfg.BetterHRBUSTPublicKey, cfg.BetterHRBUSTExpectedAud)
	h := NewAuthHandler(db, cfg, nil, nil).WithVerification(verifySvc)

	r := gin.New()
	r.POST("/detect", h.DetectBetterHRBUSTAccount)
	r.POST("/quick-login", h.QuickLoginBetterHRBUST)

	now := time.Now()
	// 1. Unmatched student ID -> matched=false
	unmatchedTok := signClientAssertionForTest(t, priv, map[string]any{
		"aud":        "hrbust-nekohub",
		"exp":        now.Add(2 * time.Minute).Unix(),
		"jti":        "detect-unmatched",
		"purpose":    verification.PurposeClientDetect,
		"student_id": "2023999999",
	})
	req1 := httptest.NewRequest(http.MethodPost, "/detect", bytes.NewBufferString(`{"client_token":"`+unmatchedTok+`"}`))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Fatalf("detect unmatched status=%d body=%s", w1.Code, w1.Body.String())
	}
	var resp1 map[string]any
	_ = json.Unmarshal(w1.Body.Bytes(), &resp1)
	if resp1["matched"] != false {
		t.Fatalf("expected matched=false, got %+v", resp1)
	}

	// 2. Matched student ID -> matched=true with masked email
	matchedTok := signClientAssertionForTest(t, priv, map[string]any{
		"aud":        "hrbust-nekohub",
		"exp":        now.Add(2 * time.Minute).Unix(),
		"jti":        "detect-matched",
		"purpose":    verification.PurposeClientDetect,
		"student_id": "2023010001",
	})
	req2 := httptest.NewRequest(http.MethodPost, "/detect", bytes.NewBufferString(`{"client_token":"`+matchedTok+`"}`))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("detect matched status=%d body=%s", w2.Code, w2.Body.String())
	}
	var resp2 struct {
		Matched bool `json:"matched"`
		Account struct {
			Nickname    string `json:"nickname"`
			EmailMasked string `json:"email_masked"`
		} `json:"account"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &resp2)
	if !resp2.Matched || resp2.Account.Nickname != "软工猫猫" || resp2.Account.EmailMasked != "ne***@example.com" {
		t.Fatalf("unexpected detect response: %+v", resp2)
	}

	// 3. Passing detect token to quick-login must fail (purpose isolation)
	reqBadPurpose := httptest.NewRequest(http.MethodPost, "/quick-login", bytes.NewBufferString(`{"client_token":"`+matchedTok+`"}`))
	reqBadPurpose.Header.Set("Content-Type", "application/json")
	wBad := httptest.NewRecorder()
	r.ServeHTTP(wBad, reqBadPurpose)
	if wBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when using detect token for quick-login, got %d", wBad.Code)
	}

	// 4. Valid quick-login token succeeds once, and replay fails
	quickTok := signClientAssertionForTest(t, priv, map[string]any{
		"aud":        "hrbust-nekohub",
		"exp":        now.Add(2 * time.Minute).Unix(),
		"jti":        "quick-1",
		"purpose":    verification.PurposeQuickLogin,
		"student_id": "2023010001",
	})
	req3 := httptest.NewRequest(http.MethodPost, "/quick-login", bytes.NewBufferString(`{"client_token":"`+quickTok+`"}`))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusOK {
		t.Fatalf("quick-login status=%d body=%s", w3.Code, w3.Body.String())
	}
	var resp3 map[string]any
	_ = json.Unmarshal(w3.Body.Bytes(), &resp3)
	if resp3["token"] == "" || resp3["token"] == nil {
		t.Fatalf("expected session token, got %+v", resp3)
	}

	reqReplay := httptest.NewRequest(http.MethodPost, "/quick-login", bytes.NewBufferString(`{"client_token":"`+quickTok+`"}`))
	reqReplay.Header.Set("Content-Type", "application/json")
	wReplay := httptest.NewRecorder()
	r.ServeHTTP(wReplay, reqReplay)
	if wReplay.Code != http.StatusConflict {
		t.Fatalf("expected 409 on replay, got %d", wReplay.Code)
	}
}

func TestFindMajorAndValidateGradeGraduated(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&model.Major{}); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}
	major := model.Major{College: "计算机科学与技术学院", Code: "080901", Name: "计算机科学与技术"}
	if err := db.Create(&major).Error; err != nil {
		t.Fatalf("create major failed: %v", err)
	}
	h := NewAuthHandler(db, nil, nil, nil)

	if m, msg := h.findMajorAndValidateGrade(major.ID, 5); msg != "" || m == nil || m.ID != major.ID {
		t.Fatalf("expected grade=5 (已毕业) to be valid, got major=%+v msg=%q", m, msg)
	}
	if _, msg := h.findMajorAndValidateGrade(major.ID, 6); msg == "" {
		t.Fatalf("expected grade=6 to be rejected")
	}
	if _, msg := h.findMajorAndValidateGrade(major.ID, 0); msg == "" {
		t.Fatalf("expected grade=0 to be rejected for normal profile")
	}
}

func TestUpdateProfileNicknameAIModeration(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&model.Major{}, &model.User{}); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}
	major := model.Major{College: "计算机科学与技术学院", Code: "080901", Name: "计算机科学与技术"}
	if err := db.Create(&major).Error; err != nil {
		t.Fatal(err)
	}
	user := model.User{
		Email:        "mod@example.com",
		PasswordHash: "x",
		Nickname:     "原始昵称",
		MajorID:      &major.ID,
		Grade:        2,
		Role:         model.RoleUser,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}

	flagged := true
	aiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if flagged {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"flagged\":true,\"reason\":\"违规昵称\"}"}}]}`))
		} else {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"flagged\":false,\"reason\":\"\"}"}}]}`))
		}
	}))
	defer aiServer.Close()

	modSvc := moderation.NewService(nil, moderation.Config{
		Enabled: true,
		BaseURL: aiServer.URL + "/v1",
		APIKey:  "test-key",
		Model:   "test-model",
		Timeout: 2 * time.Second,
	})
	h := NewAuthHandler(db, nil, nil, nil).WithModeration(modSvc)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, &user)
		c.Next()
	})
	r.PATCH("/auth/profile", h.UpdateProfile)

	// 1. Flagged nickname is rejected
	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodPatch, "/auth/profile", bytes.NewBufferString(
		`{"nickname":"违禁词昵称","major_id":1,"grade":2}`,
	))
	req1.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on flagged nickname, got %d (%s)", w1.Code, w1.Body.String())
	}
	var reloaded model.User
	_ = db.First(&reloaded, user.ID).Error
	if reloaded.Nickname != "原始昵称" {
		t.Fatalf("expected nickname unchanged, got %q", reloaded.Nickname)
	}

	// 2. Clean nickname is allowed
	flagged = false
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPatch, "/auth/profile", bytes.NewBufferString(
		`{"nickname":"理工好猫猫","major_id":1,"grade":5}`,
	))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 on clean nickname, got %d (%s)", w2.Code, w2.Body.String())
	}
	_ = db.First(&reloaded, user.ID).Error
	if reloaded.Nickname != "理工好猫猫" || reloaded.Grade != 5 {
		t.Fatalf("expected updated nickname and grade=5, got nickname=%q grade=%d", reloaded.Nickname, reloaded.Grade)
	}
}
