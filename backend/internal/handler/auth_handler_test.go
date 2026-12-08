package handler

import (
	"bytes"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/verification"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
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
	m := model.Material{
		ID:         12,
		Title:      "高数期中",
		MajorID:    1,
		Major:      model.Major{College: "理学院", Name: "信息与计算科学"},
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
