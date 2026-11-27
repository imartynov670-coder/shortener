package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
)

const (
	secretKey  = "super-secret-key"
	CookieName = "user_id"
)

// sign вычисляет HMAC-SHA256 подпись для userID.
func sign(userID string) string {
	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(userID))
	return hex.EncodeToString(h.Sum(nil))
}

// GenerateUserID генерирует криптостойкий случайный ID.
func GenerateUserID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// BuildCookieValue возвращает значение cookie формата "userID:signature".
func BuildCookieValue(userID string) string {
	return userID + ":" + sign(userID)
}

// ParseCookieValue разбирает значение cookie.
func ParseCookieValue(value string) (userID, signature string, ok bool) {
	parts := strings.SplitN(value, ":", 2)
	if len(parts) != 2 || parts[0] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}

// VerifySignature проверяет подпись в постоянном времени.
func VerifySignature(userID, signature string) bool {
	expected, err1 := hex.DecodeString(sign(userID))
	actual, err2 := hex.DecodeString(signature)
	if err1 != nil || err2 != nil {
		return false
	}
	return hmac.Equal(expected, actual)
}

// SetUserCookie устанавливает подписанную cookie пользователя.
func SetUserCookie(w http.ResponseWriter, userID string) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    BuildCookieValue(userID),
		Path:     "/",
		HttpOnly: true,
	})
}
