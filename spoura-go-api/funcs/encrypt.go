package funcs

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"os"

	"golang.org/x/crypto/bcrypt"
)

func Encrypt(str string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(str), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	hashedStr := string(hashedBytes)
	return hashedStr, nil
}

func EncryptCheck(str, hashedStr string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedStr), []byte(str))
	return err == nil
}

func EncryptWithPrivateKey(data string) (string, error) {
	key, err := base64.StdEncoding.DecodeString(os.Getenv("SESSION_KEY"))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return "", err
	}
	encryptedData := gcm.Seal(nonce, nonce, []byte(data), nil)
	encryptedString := base64.StdEncoding.EncodeToString(encryptedData)
	return encryptedString, nil
}

func DecryptWithPrivateKey(encryptedData string) (string, error) {
	key, err := base64.StdEncoding.DecodeString(os.Getenv("SESSION_KEY"))
	if err != nil {
		return "", err
	}
	encryptedBytes, err := base64.StdEncoding.DecodeString(encryptedData)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(encryptedBytes) < nonceSize {
		return "", errors.New("encrypted data too short")
	}
	nonce, ciphertext := encryptedBytes[:nonceSize], encryptedBytes[nonceSize:]
	decryptedData, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	decryptedString := string(decryptedData)
	return decryptedString, nil
}

// GenerateRandomString returns a cryptographically random URL-safe string of
// the requested length. It returns an error instead of silently continuing if
// the system random source fails, because session keys must never be weak.
func GenerateRandomString(length int) (string, error) {
	if length <= 0 {
		return "", errors.New("length must be greater than zero")
	}

	// base64 expands by 4/3, so request enough bytes to cover the length.
	bytesNeeded := (length*6)/8 + 1
	randomBytes := make([]byte, bytesNeeded)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	randomStr := base64.RawURLEncoding.EncodeToString(randomBytes)
	if len(randomStr) < length {
		return "", errors.New("failed to generate random string of requested length")
	}

	return randomStr[:length], nil
}
