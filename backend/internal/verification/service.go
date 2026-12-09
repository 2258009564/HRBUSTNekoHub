package verification

import (
	"context"
	"errors"
	"hrbust-nekohub/internal/model"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Service coordinates campus verification providers and enforces unified student-ID hashing
// and cross-account/cross-channel uniqueness guarantees.
type Service struct {
	db        *gorm.DB
	salt      string
	now       func() time.Time
	providers map[string]VerificationProvider
	order     []string
	edu       *EduEmailProvider
	sso       *SSOProvider
}

func NewService(db *gorm.DB, salt string, mailer MailSender) *Service {
	s := &Service{
		db:        db,
		salt:      salt,
		now:       time.Now,
		providers: make(map[string]VerificationProvider),
	}
	edu := NewEduEmailProvider(salt, mailer, func() time.Time { return s.now() })
	sso := NewSSOProvider("", "", func() time.Time { return s.now() })
	s.edu = edu
	s.sso = sso
	s.RegisterProvider(edu)
	s.RegisterProvider(sso)
	s.RegisterProvider(&ManualProvider{})
	return s
}

// ConfigureSSO sets the Ed25519 public key and expected audience for BetterHRBUST Desktop SSO tokens.
func (s *Service) ConfigureSSO(pubKeyB64, expectedAud string) {
	sso := NewSSOProvider(pubKeyB64, expectedAud, func() time.Time { return s.now() })
	s.sso = sso
	s.RegisterProvider(sso)
}

// SetClock overrides the clock used for timestamps and TTL checks (intended for tests).
func (s *Service) SetClock(fn func() time.Time) {
	if fn == nil {
		fn = time.Now
	}
	s.now = fn
	if s.edu != nil {
		s.edu.now = fn
	}
	if s.sso != nil {
		s.sso.now = fn
	}
}

func (s *Service) RegisterProvider(p VerificationProvider) {
	if p == nil {
		return
	}
	method := p.Method()
	if _, exists := s.providers[method]; !exists {
		s.order = append(s.order, method)
	}
	s.providers[method] = p
}

// ListMethods returns self-service verification channels in registration order.
func (s *Service) ListMethods() []ProviderInfo {
	out := make([]ProviderInfo, 0, len(s.order))
	for _, method := range s.order {
		p := s.providers[method]
		if p != nil && p.SelfService() {
			out = append(out, p.Info())
		}
	}
	return out
}

// SendEduCode triggers verification code delivery for the edu_email provider.
func (s *Service) SendEduCode(ctx context.Context, user *model.User, rawEduEmail string) error {
	if s.edu == nil {
		return ErrProviderUnavailable
	}
	return s.edu.SendCode(ctx, s.db, user, rawEduEmail)
}

// VerifyClientAssertion 校验 BetterHRBUST 客户端签发的学号识别或快捷登录凭证。
func (s *Service) VerifyClientAssertion(expectedPurpose, rawToken string, singleUse bool) (string, error) {
	if s.sso == nil {
		return "", ErrProviderUnavailable
	}
	return s.sso.VerifyClientAssertion(expectedPurpose, rawToken, singleUse)
}

// VerifySelfService restricts VerifyWithProvider to user-facing self-service providers (excluding manual).
func (s *Service) VerifySelfService(ctx context.Context, userID uint, method string, payload VerifyPayload) (*model.User, error) {
	provider, ok := s.providers[strings.TrimSpace(method)]
	if !ok || !provider.SelfService() {
		return nil, ErrUnknownMethod
	}
	return s.VerifyWithProvider(ctx, userID, method, payload)
}

// VerifyWithProvider runs channel-specific credential verification and converges into the unified
// student ID hashing and persistence transaction.
func (s *Service) VerifyWithProvider(ctx context.Context, userID uint, method string, payload VerifyPayload) (*model.User, error) {
	provider, ok := s.providers[strings.TrimSpace(method)]
	if !ok {
		return nil, ErrUnknownMethod
	}
	if !provider.Info().Available {
		return nil, ErrProviderUnavailable
	}

	var updated model.User
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.First(&user, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrUserNotFound
			}
			return err
		}
		if user.IsBanned {
			return ErrUserBanned
		}
		if user.IsVerified {
			return ErrAlreadyVerified
		}

		studentID, err := provider.ExtractAndVerify(ctx, tx, &user, payload)
		if err != nil {
			return err
		}
		if err := s.verifyUserWithStudentIDTx(tx, &user, studentID, provider.Method()); err != nil {
			return err
		}
		if err := tx.Preload("Major").First(&updated, userID).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// VerifyUserWithStudentID is the unified persistence entry point shared across all verification channels:
// validate student ID -> compute salted HMAC-SHA256 hash -> check cross-account/banned uniqueness -> atomically verify user.
func (s *Service) VerifyUserWithStudentID(ctx context.Context, userID uint, studentID, method string) (*model.User, error) {
	method = strings.TrimSpace(method)
	if _, ok := s.providers[method]; !ok {
		return nil, ErrUnknownMethod
	}

	var updated model.User
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.First(&user, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrUserNotFound
			}
			return err
		}
		if err := s.verifyUserWithStudentIDTx(tx, &user, studentID, method); err != nil {
			return err
		}
		if err := tx.Preload("Major").First(&updated, userID).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *Service) verifyUserWithStudentIDTx(tx *gorm.DB, user *model.User, rawStudentID, method string) error {
	if _, ok := s.providers[method]; !ok {
		return ErrUnknownMethod
	}
	normID, err := NormalizeStudentID(rawStudentID)
	if err != nil {
		return err
	}
	studentHash, err := HashStudentID(s.salt, normID)
	if err != nil {
		return err
	}

	if user.IsBanned {
		return ErrUserBanned
	}
	if user.IsVerified {
		return ErrAlreadyVerified
	}
	if user.StudentIDHash != nil && *user.StudentIDHash != "" && *user.StudentIDHash != studentHash {
		return ErrStudentIDAlreadyBound
	}

	if err := checkStudentIDAvailable(tx, user.ID, studentHash); err != nil {
		return err
	}

	now := s.now()
	res := tx.Model(&model.User{}).
		Where("id = ? AND is_verified = ? AND is_banned = ?", user.ID, false, false).
		Updates(map[string]any{
			"is_verified":         true,
			"verified_at":         &now,
			"student_id_hash":     studentHash,
			"verification_method": method,
		})
	if res.Error != nil {
		if isUniqueConstraintError(res.Error) {
			if checkErr := checkStudentIDAvailable(tx, user.ID, studentHash); checkErr != nil {
				return checkErr
			}
			return ErrStudentIDAlreadyBound
		}
		return res.Error
	}
	if res.RowsAffected == 0 {
		var latest model.User
		if err := tx.First(&latest, user.ID).Error; err == nil {
			if latest.IsBanned {
				return ErrUserBanned
			}
			if latest.IsVerified {
				return ErrAlreadyVerified
			}
		}
		return ErrUserNotFound
	}
	return nil
}

// AdminExemptVerify grants manual verification without binding a student ID (for admins or special exemptions).
func (s *Service) AdminExemptVerify(ctx context.Context, userID uint) (*model.User, error) {
	var updated model.User
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.First(&user, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrUserNotFound
			}
			return err
		}
		if user.IsBanned {
			return ErrUserBanned
		}
		if user.IsVerified {
			return ErrAlreadyVerified
		}
		now := s.now()
		res := tx.Model(&model.User{}).
			Where("id = ? AND is_verified = ? AND is_banned = ?", user.ID, false, false).
			Updates(map[string]any{
				"is_verified":         true,
				"verified_at":         &now,
				"verification_method": model.VerificationMethodManual,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrAlreadyVerified
		}
		return tx.Preload("Major").First(&updated, userID).Error
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// AdminRevokeVerification revokes verification for an unbanned user and releases its student ID hash.
// Banned users remain locked so their student ID hash cannot be reused to bypass the ban.
func (s *Service) AdminRevokeVerification(ctx context.Context, userID uint) (*model.User, error) {
	var updated model.User
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.First(&user, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrUserNotFound
			}
			return err
		}
		if user.IsBanned {
			return ErrBannedUserLocked
		}
		if err := tx.Model(&model.User{}).
			Where("id = ? AND is_banned = ?", user.ID, false).
			Updates(map[string]any{
				"is_verified":         false,
				"is_featured_author":  false,
				"verified_at":         nil,
				"student_id_hash":     nil,
				"verification_method": "",
			}).Error; err != nil {
			return err
		}
		return tx.Preload("Major").First(&updated, userID).Error
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func checkStudentIDAvailable(db *gorm.DB, currentUserID uint, studentHash string) error {
	var conflict model.User
	err := db.Select("id", "is_banned").
		Where("student_id_hash = ? AND id <> ?", studentHash, currentUserID).
		First(&conflict).Error
	if err == nil {
		if conflict.IsBanned {
			return ErrStudentIDLockedByBanned
		}
		return ErrStudentIDAlreadyBound
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	return err
}

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique") ||
		strings.Contains(msg, "duplicate") ||
		strings.Contains(msg, "23505")
}
