// Package miniappauth проверяет Telegram Mini App initData по HMAC-SHA256.
// Данные пользователя можно использовать только после этой проверки на сервере.
package miniappauth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

var ErrInvalid = errors.New("недействительные данные Telegram Mini App")

type User struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
}

// Verify возвращает подтверждённого Telegram-пользователя.
// maxAge задаёт срок жизни initData: рекомендуется не более 24 часов.
func Verify(raw, botToken string, now time.Time, maxAge time.Duration) (User, error) {
	var user User
	if raw == "" || len(raw) > 16384 || botToken == "" || maxAge <= 0 {
		return user, ErrInvalid
	}
	fields, err := url.ParseQuery(raw)
	if err != nil {
		return user, ErrInvalid
	}
	for _, values := range fields {
		if len(values) != 1 { // Не принимаем неоднозначные дублирующиеся поля.
			return user, ErrInvalid
		}
	}
	providedHash, err := hex.DecodeString(fields.Get("hash"))
	if err != nil || len(providedHash) != sha256.Size {
		return user, ErrInvalid
	}
	keys := make([]string, 0, len(fields))
	for k := range fields {
		if k != "hash" && k != "signature" { // signature используется для проверки третьей стороной.
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+fields.Get(key))
	}
	secretMac := hmac.New(sha256.New, []byte("WebAppData"))
	_, _ = secretMac.Write([]byte(botToken))
	secret := secretMac.Sum(nil)
	expectedMac := hmac.New(sha256.New, secret)
	_, _ = expectedMac.Write([]byte(strings.Join(parts, "\n")))
	if !hmac.Equal(providedHash, expectedMac.Sum(nil)) {
		return user, ErrInvalid
	}
	authDate, err := strconv.ParseInt(fields.Get("auth_date"), 10, 64)
	if err != nil || authDate <= 0 {
		return user, ErrInvalid
	}
	issuedAt := time.Unix(authDate, 0)
	if issuedAt.After(now.Add(5*time.Minute)) || now.Sub(issuedAt) > maxAge {
		return user, ErrInvalid
	}
	if err := json.Unmarshal([]byte(fields.Get("user")), &user); err != nil || user.ID <= 0 {
		return User{}, ErrInvalid
	}
	return user, nil
}
