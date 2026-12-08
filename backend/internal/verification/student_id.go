package verification

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

const (
	// EduEmailDomain is the official HRBUST student email domain accepted for campus verification.
	EduEmailDomain = "stu.hrbust.edu.cn"
	// EduEmailTargetPrefix namespaces hashed campus email targets inside EmailCode.Email so plaintext never hits DB.
	EduEmailTargetPrefix = "edu:"
)

var (
	studentIDPattern = regexp.MustCompile(`^[a-z0-9]{8,16}$`)

	ErrInvalidStudentID = errors.New("学号格式不正确，需为 8 至 16 位数字或字母")
	ErrInvalidEduEmail  = errors.New("请输入 <学号>@stu.hrbust.edu.cn 格式的哈尔滨理工大学校内邮箱")
	ErrEmptyHashSalt    = errors.New("校园身份认证密钥未配置")
)

// NormalizeStudentID trims whitespace, lowercases letters, and validates the 8-16 char alphanumeric student ID format.
func NormalizeStudentID(raw string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if !studentIDPattern.MatchString(norm) {
		return "", ErrInvalidStudentID
	}
	return norm, nil
}

// ExtractStudentIDFromEduEmail validates "<student_id>@stu.hrbust.edu.cn" (case-insensitive, trimmed)
// and returns the normalized student ID alongside the normalized email address.
func ExtractStudentIDFromEduEmail(rawEmail string) (studentID string, normalizedEmail string, err error) {
	trimmed := strings.ToLower(strings.TrimSpace(rawEmail))
	parts := strings.Split(trimmed, "@")
	if len(parts) != 2 || parts[1] != EduEmailDomain {
		return "", "", ErrInvalidEduEmail
	}
	studentID, err = NormalizeStudentID(parts[0])
	if err != nil {
		return "", "", fmt.Errorf("%w（学号需为 8 至 16 位数字或字母）", ErrInvalidEduEmail)
	}
	return studentID, studentID + "@" + EduEmailDomain, nil
}

// HashStudentID computes an irreversible HMAC-SHA256 hex digest of the normalized student ID.
func HashStudentID(salt, studentID string) (string, error) {
	if strings.TrimSpace(salt) == "" {
		return "", ErrEmptyHashSalt
	}
	norm, err := NormalizeStudentID(studentID)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, []byte(salt))
	_, _ = mac.Write([]byte(norm))
	return hex.EncodeToString(mac.Sum(nil)), nil
}

// EduEmailTargetKey builds a non-reversible target key stored in EmailCode.Email for edu verification.
func EduEmailTargetKey(studentIDHash string) string {
	return EduEmailTargetPrefix + studentIDHash
}

// Generate6DigitCode generates a cryptographically random 6-digit numeric verification code.
func Generate6DigitCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// HashCode computes a salted SHA-256 digest binding a verification code to its target key.
func HashCode(targetKey, code string) string {
	sum := sha256.Sum256([]byte(targetKey + ":" + code))
	return hex.EncodeToString(sum[:])
}
