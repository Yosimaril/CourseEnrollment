package idcipher

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	ScopeAdmin      = "admin"
	ScopeStudent    = "student"
	ScopeCourse     = "course"
	ScopeCoursePlan = "course_plan"
)

var (
	ErrMissingKey   = errors.New("ID_ENCRYPTION_KEY environment variable not set")
	ErrInvalidKey   = errors.New("ID_ENCRYPTION_KEY must be a 64-character hex-encoded 256-bit key")
	ErrInvalidToken = errors.New("invalid encrypted id")
)

func loadKey() ([]byte, error) {
	raw := strings.TrimSpace(os.Getenv("ID_ENCRYPTION_KEY"))
	if raw == "" {
		return nil, ErrMissingKey
	}

	key, err := hex.DecodeString(raw)
	if err != nil || len(key) != 32 {
		return nil, ErrInvalidKey
	}

	return key, nil
}

func newGCM() (cipher.AEAD, error) {
	key, err := loadKey()
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	return cipher.NewGCM(block)
}

// EncryptID encrypts an internal uint ID with AES-256-GCM using a fresh random nonce
// and scope-bound AAD, returning a URL-safe unpadded Base64 token.
func EncryptID(scope string, id uint) (string, error) {
	if id == 0 {
		return "", fmt.Errorf("%w: zero id", ErrInvalidToken)
	}

	gcm, err := newGCM()
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	var plaintext [8]byte
	binary.BigEndian.PutUint64(plaintext[:], uint64(id))

	sealed := gcm.Seal(nonce, nonce, plaintext[:], []byte(scope))
	return base64.RawURLEncoding.EncodeToString(sealed), nil
}

// DecryptID decodes and authenticates a URL-safe Base64 AES-256-GCM token
// for the given scope and returns the internal uint ID.
func DecryptID(scope string, token string) (uint, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return 0, ErrInvalidToken
	}

	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return 0, ErrInvalidToken
	}

	gcm, err := newGCM()
	if err != nil {
		return 0, err
	}

	nonceSize := gcm.NonceSize()
	expectedLen := nonceSize + 8 + gcm.Overhead()
	if len(raw) != expectedLen {
		return 0, ErrInvalidToken
	}

	nonce := raw[:nonceSize]
	ciphertext := raw[nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, []byte(scope))
	if err != nil || len(plaintext) != 8 {
		return 0, ErrInvalidToken
	}

	val := binary.BigEndian.Uint64(plaintext)
	if val == 0 || val > uint64(^uint(0)) {
		return 0, ErrInvalidToken
	}

	return uint(val), nil
}

// DecryptIDs decrypts a slice of encrypted IDs under the same scope.
func DecryptIDs(scope string, tokens []string) ([]uint, error) {
	ids := make([]uint, 0, len(tokens))
	for _, token := range tokens {
		id, err := DecryptID(scope, token)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}
