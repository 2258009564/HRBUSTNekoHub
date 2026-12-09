package agentupload

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"time"
)

const (
	TTL      = 30 * time.Minute
	prefix   = "nh_up_"
	keyBytes = 32
)

func NewKey() string {
	var secret [keyBytes]byte
	rand.Read(secret[:])
	return prefix + base64.RawURLEncoding.EncodeToString(secret[:])
}

func Digest(key string) (string, bool) {
	if !strings.HasPrefix(key, prefix) || len(key) != len(prefix)+base64.RawURLEncoding.EncodedLen(keyBytes) {
		return "", false
	}
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:]), true
}
