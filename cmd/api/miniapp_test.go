package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"
)

func signForMiniAppTest(token string, items url.Values) string {
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, key+"="+items.Get(key))
	}
	secret := hmac.New(sha256.New, []byte("WebAppData"))
	_, _ = secret.Write([]byte(token))
	mac := hmac.New(sha256.New, secret.Sum(nil))
	_, _ = mac.Write([]byte(strings.Join(lines, "\n")))
	items.Set("hash", hex.EncodeToString(mac.Sum(nil)))
	return items.Encode()
}

func TestMiniAppAuthUsesSignedUserID(t *testing.T) {
	token := "123:test-token"
	raw := signForMiniAppTest(token, url.Values{
		"auth_date": {fmt.Sprint(time.Now().Unix())},
		"user":      {`{"id":987654321,"first_name":"Go"}`},
	})
	handler := miniAppAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if miniAppUser(r).ID != 987654321 {
			t.Errorf("unexpected verified telegram ID")
		}
		w.WriteHeader(http.StatusNoContent)
	}), token)

	valid := httptest.NewRequest(http.MethodGet, "/api/miniapp/me?telegram_id=42", nil)
	valid.Header.Set("X-Telegram-Init-Data", raw)
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, valid)
	if result.Code != http.StatusNoContent {
		t.Fatalf("signed request rejected: %d", result.Code)
	}

	invalid := httptest.NewRequest(http.MethodGet, "/api/miniapp/me", nil)
	result2 := httptest.NewRecorder()
	handler.ServeHTTP(result2, invalid)
	if result2.Code != http.StatusUnauthorized {
		t.Fatalf("missing initData should be 401, got %d", result2.Code)
	}
}
