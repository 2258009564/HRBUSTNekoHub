package verification

import (
	"context"
	"errors"
	"fmt"
	"hrbust-nekohub/internal/model"
	"strings"
	"time"

	"gorm.io/gorm"
)

const (
	EduCodeTTL      = 10 * time.Minute
	EduSendCooldown = 60 * time.Second
)

var (
	ErrUnknownMethod           = errors.New("不支持的校园身份认证方式")
	ErrProviderUnavailable     = errors.New("该校园身份认证方式暂未开放")
	ErrUserNotFound            = errors.New("账号不存在")
	ErrUserBanned              = errors.New("当前账号已被禁言或封禁，无法进行身份认证")
	ErrAlreadyVerified         = errors.New("当前账号已完成校园身份认证，无需重复认证")
	ErrStudentIDAlreadyBound   = errors.New("该学号已被其他账号绑定认证，无法重复认证")
	ErrStudentIDLockedByBanned = errors.New("该学号关联的账号已被封禁，学号已锁定，无法用于认证")
	ErrBannedUserLocked        = errors.New("该账号已被封禁，学号认证记录已永久锁定，禁止撤销认证")
	ErrRateLimited             = errors.New("发送过于频繁，请 60 秒后再试")
	ErrMailerUnavailable       = errors.New("邮件发送服务暂不可用，请联系管理员处理")
	ErrMailSendFailed          = errors.New("验证码邮件发送失败，请稍后重试")
	ErrCodeInvalidOrExpired    = errors.New("验证码无效或已过期，请重新获取")
	ErrCodeMismatch            = errors.New("验证码错误")
	ErrEmptyCode               = errors.New("请输入 6 位数字验证码")
)

// MailSender abstracts email delivery so verification providers can be tested without SMTP.
type MailSender interface {
	Enabled() bool
	SendVerificationCode(ctx context.Context, to, code string) error
	SendCampusVerificationCode(ctx context.Context, to, code string) error
}

// ProviderInfo describes a verification channel exposed to client applications.
type ProviderInfo struct {
	Method      string `json:"method"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Available   bool   `json:"available"`
	StatusHint  string `json:"status_hint,omitempty"`
}

// VerifyPayload holds channel-specific credentials submitted to a VerificationProvider.
type VerifyPayload struct {
	EduEmail  string
	Code      string
	SSOToken  string
	StudentID string
}

// VerificationProvider defines an identity verification channel that extracts and validates a student ID.
type VerificationProvider interface {
	Method() string
	Info() ProviderInfo
	SelfService() bool
	ExtractAndVerify(ctx context.Context, tx *gorm.DB, user *model.User, payload VerifyPayload) (string, error)
}

// EduEmailProvider verifies campus identity via "<student_id>@stu.hrbust.edu.cn" OTP codes.
type EduEmailProvider struct {
	salt   string
	mailer MailSender
	now    func() time.Time
}

func NewEduEmailProvider(salt string, m MailSender, now func() time.Time) *EduEmailProvider {
	if now == nil {
		now = time.Now
	}
	return &EduEmailProvider{salt: salt, mailer: m, now: now}
}

func (p *EduEmailProvider) Method() string { return model.VerificationMethodEduEmail }

func (p *EduEmailProvider) SelfService() bool { return true }

func (p *EduEmailProvider) Info() ProviderInfo {
	return ProviderInfo{
		Method:      model.VerificationMethodEduEmail,
		Name:        "校内邮箱认证",
		Description: "使用 @stu.hrbust.edu.cn 校内邮箱接收 6 位验证码完成自助认证",
		Available:   true,
	}
}

// SendCode validates campus email format, checks cross-account student ID lock & cooldown,
// sends a 6-digit code, and persists only hashed target metadata in EmailCode.
func (p *EduEmailProvider) SendCode(ctx context.Context, db *gorm.DB, user *model.User, rawEduEmail string) error {
	if user == nil {
		return ErrUserNotFound
	}
	if user.IsBanned {
		return ErrUserBanned
	}
	if user.IsVerified {
		return ErrAlreadyVerified
	}

	studentID, normalizedEmail, err := ExtractStudentIDFromEduEmail(rawEduEmail)
	if err != nil {
		return err
	}
	studentHash, err := HashStudentID(p.salt, studentID)
	if err != nil {
		return err
	}
	if user.StudentIDHash != nil && *user.StudentIDHash != "" && *user.StudentIDHash != studentHash {
		return ErrStudentIDAlreadyBound
	}
	if err := checkStudentIDAvailable(db.WithContext(ctx), user.ID, studentHash); err != nil {
		return err
	}

	targetKey := EduEmailTargetKey(studentHash)
	cutoff := p.now().Add(-EduSendCooldown)
	var recent model.EmailCode
	if err := db.WithContext(ctx).
		Where("purpose = ? AND created_at > ? AND (email = ? OR user_id = ?)",
			model.EmailCodePurposeEduVerify, cutoff, targetKey, user.ID).
		Order("created_at DESC").
		First(&recent).Error; err == nil {
		return ErrRateLimited
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	if p.mailer == nil || !p.mailer.Enabled() {
		return ErrMailerUnavailable
	}

	code, err := Generate6DigitCode()
	if err != nil {
		return fmt.Errorf("生成验证码失败: %w", err)
	}
	if err := p.mailer.SendCampusVerificationCode(ctx, normalizedEmail, code); err != nil {
		return fmt.Errorf("%w: %v", ErrMailSendFailed, err)
	}

	uid := user.ID
	now := p.now()
	record := model.EmailCode{
		UserID:    &uid,
		Email:     targetKey,
		CodeHash:  HashCode(targetKey, code),
		Purpose:   model.EmailCodePurposeEduVerify,
		ExpiresAt: now.Add(EduCodeTTL),
		CreatedAt: now,
	}
	return db.WithContext(ctx).Create(&record).Error
}

func (p *EduEmailProvider) ExtractAndVerify(ctx context.Context, tx *gorm.DB, user *model.User, payload VerifyPayload) (string, error) {
	code := strings.TrimSpace(payload.Code)
	if code == "" {
		return "", ErrEmptyCode
	}
	studentID, _, err := ExtractStudentIDFromEduEmail(payload.EduEmail)
	if err != nil {
		return "", err
	}
	studentHash, err := HashStudentID(p.salt, studentID)
	if err != nil {
		return "", err
	}
	targetKey := EduEmailTargetKey(studentHash)

	var emailCode model.EmailCode
	if err := tx.WithContext(ctx).
		Where("email = ? AND purpose = ? AND user_id = ? AND used = ? AND expires_at > ?",
			targetKey, model.EmailCodePurposeEduVerify, user.ID, false, p.now()).
		Order("created_at DESC").
		First(&emailCode).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrCodeInvalidOrExpired
		}
		return "", err
	}

	if emailCode.CodeHash != HashCode(targetKey, code) {
		return "", ErrCodeMismatch
	}

	res := tx.WithContext(ctx).Model(&model.EmailCode{}).
		Where("id = ? AND used = ?", emailCode.ID, false).
		Update("used", true)
	if res.Error != nil {
		return "", res.Error
	}
	if res.RowsAffected == 0 {
		return "", ErrCodeInvalidOrExpired
	}

	// Invalidate any older unused campus codes for the same user.
	_ = tx.WithContext(ctx).Model(&model.EmailCode{}).
		Where("user_id = ? AND purpose = ? AND used = ? AND id <> ?",
			user.ID, model.EmailCodePurposeEduVerify, false, emailCode.ID).
		Update("used", true).Error

	return studentID, nil
}

// SSOProvider reserves the unified campus authentication (CAS / Academic Affairs) channel.
type SSOProvider struct{}

func (p *SSOProvider) Method() string { return model.VerificationMethodSSO }

func (p *SSOProvider) SelfService() bool { return true }

func (p *SSOProvider) Info() ProviderInfo {
	return ProviderInfo{
		Method:      model.VerificationMethodSSO,
		Name:        "统一身份认证",
		Description: "通过学校统一身份认证 / 教务系统授权登录核验在校学号",
		Available:   false,
		StatusHint:  "敬请期待",
	}
}

func (p *SSOProvider) ExtractAndVerify(_ context.Context, _ *gorm.DB, _ *model.User, _ VerifyPayload) (string, error) {
	return "", ErrProviderUnavailable
}

// ManualProvider handles administrator manual verification bound to a validated student ID.
type ManualProvider struct{}

func (p *ManualProvider) Method() string { return model.VerificationMethodManual }

func (p *ManualProvider) SelfService() bool { return false }

func (p *ManualProvider) Info() ProviderInfo {
	return ProviderInfo{
		Method:      model.VerificationMethodManual,
		Name:        "管理员核验",
		Description: "由管理员在后台核验校园凭证并绑定学号",
		Available:   true,
	}
}

func (p *ManualProvider) ExtractAndVerify(_ context.Context, _ *gorm.DB, _ *model.User, payload VerifyPayload) (string, error) {
	return NormalizeStudentID(payload.StudentID)
}
