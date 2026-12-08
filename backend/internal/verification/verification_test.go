package verification

import (
	"context"
	"errors"
	"hrbust-nekohub/internal/model"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type fakeMailer struct {
	enabled bool
	sendErr error
	sent    []sentMail
}

type sentMail struct {
	to      string
	code    string
	purpose string
}

func (f *fakeMailer) Enabled() bool { return f != nil && f.enabled }

func (f *fakeMailer) SendVerificationCode(_ context.Context, to, code string) error {
	if f.sendErr != nil {
		return f.sendErr
	}
	f.sent = append(f.sent, sentMail{to: to, code: code, purpose: "register"})
	return nil
}

func (f *fakeMailer) SendCampusVerificationCode(_ context.Context, to, code string) error {
	if f.sendErr != nil {
		return f.sendErr
	}
	f.sent = append(f.sent, sentMail{to: to, code: code, purpose: "edu_verify"})
	return nil
}

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite memory db failed: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.EmailCode{}, &model.Major{}); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}
	return db
}

func seedTestUser(t *testing.T, db *gorm.DB, email, nickname string) model.User {
	t.Helper()
	u := model.User{
		Email:        email,
		PasswordHash: "hashed",
		Nickname:     nickname,
		Role:         model.RoleUser,
	}
	if err := db.Create(&u).Error; err != nil {
		t.Fatalf("create user failed: %v", err)
	}
	return u
}

func TestExtractStudentIDFromEduEmail(t *testing.T) {
	validCases := []struct {
		input     string
		wantID    string
		wantEmail string
	}{
		{"2023010101@stu.hrbust.edu.cn", "2023010101", "2023010101@stu.hrbust.edu.cn"},
		{"  2220700031@STU.HRBUST.EDU.CN  ", "2220700031", "2220700031@stu.hrbust.edu.cn"},
		{" S20241234@stu.hrbust.edu.cn ", "s20241234", "s20241234@stu.hrbust.edu.cn"},
		{"12345678@stu.hrbust.edu.cn", "12345678", "12345678@stu.hrbust.edu.cn"},
		{"ab1234567890cdef@stu.hrbust.edu.cn", "ab1234567890cdef", "ab1234567890cdef@stu.hrbust.edu.cn"},
	}

	for _, tc := range validCases {
		id, email, err := ExtractStudentIDFromEduEmail(tc.input)
		if err != nil {
			t.Fatalf("ExtractStudentIDFromEduEmail(%q) unexpected error: %v", tc.input, err)
		}
		if id != tc.wantID || email != tc.wantEmail {
			t.Fatalf("ExtractStudentIDFromEduEmail(%q) = (%q, %q), want (%q, %q)", tc.input, id, email, tc.wantID, tc.wantEmail)
		}
	}

	invalidCases := []string{
		"",
		"2023010101@hrbust.edu.cn",
		"2023010101@qq.com",
		"2023010101@mail.stu.hrbust.edu.cn",
		"1234567@stu.hrbust.edu.cn",
		"12345678901234567@stu.hrbust.edu.cn",
		"2023010101+alias@stu.hrbust.edu.cn",
		"2023.010101@stu.hrbust.edu.cn",
		"2023_010101@stu.hrbust.edu.cn",
		"张三 <2023010101@stu.hrbust.edu.cn>",
		"2023010101@a@stu.hrbust.edu.cn",
	}

	for _, raw := range invalidCases {
		if _, _, err := ExtractStudentIDFromEduEmail(raw); err == nil {
			t.Fatalf("ExtractStudentIDFromEduEmail(%q) expected error, got nil", raw)
		}
	}
}

func TestHashStudentIDConsistencyAndSaltIsolation(t *testing.T) {
	h1, err := HashStudentID("salt-secret-A", "2023010101")
	if err != nil {
		t.Fatalf("HashStudentID failed: %v", err)
	}
	h2, err := HashStudentID("salt-secret-A", "  2023010101 ")
	if err != nil {
		t.Fatalf("HashStudentID failed: %v", err)
	}
	if h1 != h2 {
		t.Fatalf("hash mismatch for same student ID: %q != %q", h1, h2)
	}
	if !regexp.MustCompile(`^[a-f0-9]{64}$`).MatchString(h1) {
		t.Fatalf("expected 64-char hex HMAC-SHA256 digest, got %q", h1)
	}

	hUpper, err := HashStudentID("salt-secret-A", "S20230101")
	if err != nil {
		t.Fatalf("HashStudentID failed: %v", err)
	}
	hLower, err := HashStudentID("salt-secret-A", "s20230101")
	if err != nil {
		t.Fatalf("HashStudentID failed: %v", err)
	}
	if hUpper != hLower {
		t.Fatalf("case normalization failed: %q != %q", hUpper, hLower)
	}

	hOtherSalt, err := HashStudentID("salt-secret-B", "2023010101")
	if err != nil {
		t.Fatalf("HashStudentID failed: %v", err)
	}
	if h1 == hOtherSalt {
		t.Fatal("different salts must produce different hashes")
	}

	if _, err := HashStudentID("   ", "2023010101"); !errors.Is(err, ErrEmptyHashSalt) {
		t.Fatalf("expected ErrEmptyHashSalt, got %v", err)
	}
}

func TestVerifyUserWithStudentIDCrossMethodAndBannedLock(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	svc := NewService(db, "test-salt-123", nil)

	u1 := seedTestUser(t, db, "u1@qq.com", "同学甲")
	u2 := seedTestUser(t, db, "u2@qq.com", "同学乙")
	u3 := seedTestUser(t, db, "u3@qq.com", "同学丙")

	// Multiple unverified users with NULL student_id_hash must coexist in uniqueIndex.
	verified1, err := svc.VerifyUserWithStudentID(ctx, u1.ID, "2023010101", model.VerificationMethodEduEmail)
	if err != nil {
		t.Fatalf("VerifyUserWithStudentID failed: %v", err)
	}
	if !verified1.IsVerified || verified1.VerificationMethod != model.VerificationMethodEduEmail || verified1.VerifiedAt == nil {
		t.Fatalf("unexpected verified user state: %+v", verified1)
	}
	if verified1.StudentIDHash == nil || len(*verified1.StudentIDHash) != 64 {
		t.Fatalf("expected 64-char StudentIDHash, got %v", verified1.StudentIDHash)
	}

	// Cross-method duplicate binding must be rejected (manual cannot reuse edu_email student ID).
	_, err = svc.VerifyUserWithStudentID(ctx, u2.ID, "2023010101", model.VerificationMethodManual)
	if !errors.Is(err, ErrStudentIDAlreadyBound) {
		t.Fatalf("expected ErrStudentIDAlreadyBound, got %v", err)
	}

	// Same method duplicate binding must be rejected.
	_, err = svc.VerifyUserWithStudentID(ctx, u2.ID, "2023010101", model.VerificationMethodEduEmail)
	if !errors.Is(err, ErrStudentIDAlreadyBound) {
		t.Fatalf("expected ErrStudentIDAlreadyBound, got %v", err)
	}

	// Ban u1 -> student_id_hash remains locked and revoking verification must fail.
	if err := db.Model(&model.User{}).Where("id = ?", u1.ID).Update("is_banned", true).Error; err != nil {
		t.Fatalf("ban user failed: %v", err)
	}
	if _, err := svc.AdminRevokeVerification(ctx, u1.ID); !errors.Is(err, ErrBannedUserLocked) {
		t.Fatalf("expected ErrBannedUserLocked, got %v", err)
	}
	_, err = svc.VerifyUserWithStudentID(ctx, u2.ID, "2023010101", model.VerificationMethodManual)
	if !errors.Is(err, ErrStudentIDLockedByBanned) {
		t.Fatalf("expected ErrStudentIDLockedByBanned, got %v", err)
	}

	// Unbanned user u3 verified via manual, revoked, then allowed to re-bind on u2.
	if _, err := svc.VerifyUserWithStudentID(ctx, u3.ID, "S20239999", model.VerificationMethodManual); err != nil {
		t.Fatalf("verify u3 failed: %v", err)
	}
	revoked3, err := svc.AdminRevokeVerification(ctx, u3.ID)
	if err != nil {
		t.Fatalf("revoke u3 failed: %v", err)
	}
	if revoked3.IsVerified || revoked3.StudentIDHash != nil || revoked3.VerificationMethod != "" {
		t.Fatalf("expected cleared verification fields on unbanned revoke, got %+v", revoked3)
	}
	if _, err := svc.VerifyUserWithStudentID(ctx, u2.ID, "s20239999", model.VerificationMethodSSO); err != nil {
		t.Fatalf("rebind after unbanned revoke failed: %v", err)
	}
}

func TestEduEmailProviderFullFlowAndPrivacy(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	mailer := &fakeMailer{enabled: true}
	svc := NewService(db, "edu-test-salt", mailer)
	svc.SetClock(func() time.Time { return now })

	u1 := seedTestUser(t, db, "normal1@qq.com", "同学A")
	u2 := seedTestUser(t, db, "normal2@qq.com", "同学B")

	// Send verification code.
	if err := svc.SendEduCode(ctx, &u1, " 2023010101@STU.HRBUST.EDU.CN "); err != nil {
		t.Fatalf("SendEduCode failed: %v", err)
	}
	if len(mailer.sent) != 1 || mailer.sent[0].to != "2023010101@stu.hrbust.edu.cn" {
		t.Fatalf("unexpected sent mail: %+v", mailer.sent)
	}
	code := mailer.sent[0].code

	// Verify DB never stores plaintext student ID or edu email.
	var storedCode model.EmailCode
	if err := db.First(&storedCode).Error; err != nil {
		t.Fatalf("load EmailCode failed: %v", err)
	}
	if strings.Contains(storedCode.Email, "2023010101") || strings.Contains(storedCode.Email, "hrbust") {
		t.Fatalf("EmailCode.Email leaked plaintext campus email: %q", storedCode.Email)
	}
	if storedCode.Purpose != model.EmailCodePurposeEduVerify {
		t.Fatalf("EmailCode.Purpose = %q, want %q", storedCode.Purpose, model.EmailCodePurposeEduVerify)
	}

	// 60s cooldown blocks rapid resend for same edu email (even from another user) or same user.
	now = now.Add(30 * time.Second)
	if err := svc.SendEduCode(ctx, &u1, "2023010101@stu.hrbust.edu.cn"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited for same user resend, got %v", err)
	}
	if err := svc.SendEduCode(ctx, &u2, "2023010101@stu.hrbust.edu.cn"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited for same edu email across accounts, got %v", err)
	}
	if err := svc.SendEduCode(ctx, &u1, "2023010102@stu.hrbust.edu.cn"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited for same user switching edu email, got %v", err)
	}

	// Wrong code must fail without consuming the code.
	if _, err := svc.VerifyWithProvider(ctx, u1.ID, model.VerificationMethodEduEmail, VerifyPayload{
		EduEmail: "2023010101@stu.hrbust.edu.cn",
		Code:     "000000",
	}); !errors.Is(err, ErrCodeMismatch) {
		t.Fatalf("expected ErrCodeMismatch, got %v", err)
	}

	// Valid code succeeds.
	verified, err := svc.VerifyWithProvider(ctx, u1.ID, model.VerificationMethodEduEmail, VerifyPayload{
		EduEmail: "2023010101@stu.hrbust.edu.cn",
		Code:     code,
	})
	if err != nil {
		t.Fatalf("VerifyWithProvider failed: %v", err)
	}
	if !verified.IsVerified || verified.VerificationMethod != model.VerificationMethodEduEmail {
		t.Fatalf("unexpected verified user: %+v", verified)
	}

	// Another user attempting to send code for already-bound student ID is blocked before sending mail.
	now = now.Add(2 * time.Minute)
	sentBefore := len(mailer.sent)
	if err := svc.SendEduCode(ctx, &u2, "2023010101@stu.hrbust.edu.cn"); !errors.Is(err, ErrStudentIDAlreadyBound) {
		t.Fatalf("expected ErrStudentIDAlreadyBound before sending email, got %v", err)
	}
	if len(mailer.sent) != sentBefore {
		t.Fatal("should not send email when student ID is already bound")
	}

	// Expired code check on u2 with a new student ID.
	if err := svc.SendEduCode(ctx, &u2, "2023010109@stu.hrbust.edu.cn"); err != nil {
		t.Fatalf("SendEduCode u2 failed: %v", err)
	}
	code2 := mailer.sent[len(mailer.sent)-1].code
	now = now.Add(EduCodeTTL + time.Second)
	if _, err := svc.VerifyWithProvider(ctx, u2.ID, model.VerificationMethodEduEmail, VerifyPayload{
		EduEmail: "2023010109@stu.hrbust.edu.cn",
		Code:     code2,
	}); !errors.Is(err, ErrCodeInvalidOrExpired) {
		t.Fatalf("expected ErrCodeInvalidOrExpired, got %v", err)
	}

	// Reserved SSO channel returns ErrProviderUnavailable.
	if _, err := svc.VerifyWithProvider(ctx, u2.ID, model.VerificationMethodSSO, VerifyPayload{SSOToken: "abc"}); !errors.Is(err, ErrProviderUnavailable) {
		t.Fatalf("expected ErrProviderUnavailable for sso, got %v", err)
	}
}
