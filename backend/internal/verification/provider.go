package verification

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"hrbust-nekohub/internal/model"
	"strings"
	"sync"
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
	ErrSSOTokenMissing         = errors.New("请提供 BetterHRBUST 授权凭证")
	ErrSSOTokenInvalid         = errors.New("校园授权凭证无效或签名校验失败")
	ErrSSOTokenExpired         = errors.New("校园授权凭证已过期，请重新在 BetterHRBUST 桌面端授权")
	ErrSSOTokenReplayed        = errors.New("该授权凭证已被使用，请重新在 BetterHRBUST 桌面端授权")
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

// SSOProvider verifies campus identity using Ed25519-signed JWTs issued by BetterHRBUST Desktop.
type SSOProvider struct {
	mu          sync.Mutex
	pubKey      ed25519.PublicKey
	expectedAud string
	now         func() time.Time
	usedJTI     map[string]int64
}

func NewSSOProvider(pubKeyB64, expectedAud string, now func() time.Time) *SSOProvider {
	if now == nil {
		now = time.Now
	}
	if strings.TrimSpace(expectedAud) == "" {
		expectedAud = "hrbust-nekohub"
	}
	p := &SSOProvider{
		expectedAud: strings.TrimSpace(expectedAud),
		now:         now,
		usedJTI:     make(map[string]int64),
	}
	if trimmed := strings.TrimSpace(pubKeyB64); trimmed != "" {
		if decoded, err := decodeEd25519PubKey(trimmed); err == nil {
			p.pubKey = decoded
		}
	}
	return p
}

func decodeEd25519PubKey(raw string) (ed25519.PublicKey, error) {
	decoded, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(raw)
		if err != nil {
			return nil, err
		}
	}
	if len(decoded) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("invalid public key length: %d", len(decoded))
	}
	return ed25519.PublicKey(decoded), nil
}

func (p *SSOProvider) Method() string { return model.VerificationMethodSSO }

func (p *SSOProvider) SelfService() bool { return true }

func (p *SSOProvider) Info() ProviderInfo {
	if len(p.pubKey) == ed25519.PublicKeySize {
		return ProviderInfo{
			Method:      model.VerificationMethodSSO,
			Name:        "BetterHRBUST验证",
			Description: "通过 BetterHRBUST 桌面端实时授权核验在校学号（不传输密码与敏感信息）",
			Available:   true,
		}
	}
	return ProviderInfo{
		Method:      model.VerificationMethodSSO,
		Name:        "BetterHRBUST验证",
		Description: "通过 BetterHRBUST 桌面端授权登录核验在校学号",
		Available:   false,
		StatusHint:  "未配置公钥",
	}
}

const (
	PurposeCampusVerify = "campus_verify"
	PurposeClientDetect = "nekohub_client_detect"
	PurposeQuickLogin   = "nekohub_quick_login"
)

type ssoTokenClaims struct {
	Issuer    string `json:"iss"`
	Audience  string `json:"aud"`
	ExpiresAt int64  `json:"exp"`
	JWTID     string `json:"jti"`
	Purpose   string `json:"purpose"`
	StudentID string `json:"student_id"`
}

// VerifySignedStudentAssertion 校验 BetterHRBUST 签发的短效 Ed25519 学生声明 JWT（按 purpose 严格隔离）。
func VerifySignedStudentAssertion(pubKey ed25519.PublicKey, expectedAud, expectedPurpose, rawToken string, now time.Time) (studentID, jti string, exp int64, err error) {
	if len(pubKey) != ed25519.PublicKeySize {
		return "", "", 0, ErrProviderUnavailable
	}
	token := strings.TrimSpace(rawToken)
	if token == "" {
		return "", "", 0, ErrSSOTokenMissing
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", "", 0, ErrSSOTokenInvalid
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", "", 0, ErrSSOTokenInvalid
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil || header.Alg != "EdDSA" {
		return "", "", 0, ErrSSOTokenInvalid
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return "", "", 0, ErrSSOTokenInvalid
	}
	if !ed25519.Verify(pubKey, []byte(parts[0]+"."+parts[1]), sig) {
		return "", "", 0, ErrSSOTokenInvalid
	}

	claimsBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", "", 0, ErrSSOTokenInvalid
	}
	var claims ssoTokenClaims
	if err := json.Unmarshal(claimsBytes, &claims); err != nil {
		return "", "", 0, ErrSSOTokenInvalid
	}

	if now.IsZero() {
		now = time.Now()
	}
	nowUnix := now.Unix()
	if claims.ExpiresAt <= nowUnix {
		return "", "", 0, ErrSSOTokenExpired
	}
	if expectedAud != "" && claims.Audience != expectedAud {
		return "", "", 0, ErrSSOTokenInvalid
	}
	purp := strings.TrimSpace(claims.Purpose)
	switch expectedPurpose {
	case "", PurposeCampusVerify:
		if purp != "" && purp != PurposeCampusVerify {
			return "", "", 0, ErrSSOTokenInvalid
		}
	default:
		if purp != expectedPurpose {
			return "", "", 0, ErrSSOTokenInvalid
		}
	}

	jti = strings.TrimSpace(claims.JWTID)
	if jti == "" {
		return "", "", 0, ErrSSOTokenInvalid
	}

	studentID, err = NormalizeStudentID(claims.StudentID)
	if err != nil {
		return "", "", 0, err
	}
	return studentID, jti, claims.ExpiresAt, nil
}

// VerifyClientAssertion 验签客户端声明 JWT，并在 singleUse=true 时执行 JTI 防重放。
func (p *SSOProvider) VerifyClientAssertion(expectedPurpose, rawToken string, singleUse bool) (string, error) {
	now := p.now()
	studentID, jti, exp, err := VerifySignedStudentAssertion(p.pubKey, p.expectedAud, expectedPurpose, rawToken, now)
	if err != nil {
		return "", err
	}
	if !singleUse {
		return studentID, nil
	}

	nowUnix := now.Unix()
	p.mu.Lock()
	defer p.mu.Unlock()
	for k, e := range p.usedJTI {
		if e <= nowUnix {
			delete(p.usedJTI, k)
		}
	}
	if _, used := p.usedJTI[jti]; used {
		return "", ErrSSOTokenReplayed
	}
	p.usedJTI[jti] = exp
	return studentID, nil
}

func (p *SSOProvider) ExtractAndVerify(_ context.Context, _ *gorm.DB, _ *model.User, payload VerifyPayload) (string, error) {
	return p.VerifyClientAssertion(PurposeCampusVerify, payload.SSOToken, true)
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
