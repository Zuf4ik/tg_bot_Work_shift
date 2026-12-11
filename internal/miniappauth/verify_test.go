package miniappauth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"
)

func signedData(token string, items url.Values) string {
	keys := make([]string, 0, len(items))
	for k := range items {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var pairs []string
	for _, k := range keys {
		pairs = append(pairs, k+"="+items.Get(k))
	}
	secret := hmac.New(sha256.New, []byte("WebAppData"))
	_, _ = secret.Write([]byte(token))
	signature := hmac.New(sha256.New, secret.Sum(nil))
	_, _ = signature.Write([]byte(strings.Join(pairs, "\n")))
	items.Set("hash", hex.EncodeToString(signature.Sum(nil)))
	return items.Encode()
}

func TestVerify(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	const token = "123456:example-token"
	source := url.Values{
		"auth_date": {fmt.Sprint(now.Unix())},
		"user":      {`{"id":987654321,"first_name":"Тест","username":"test_user"}`},
		"query_id":  {"sample-query"},
	}
	raw := signedData(token, source)
	user, err := Verify(raw, token, now, 24*time.Hour)
	if err != nil || user.ID != 987654321 {
		t.Fatalf("valid initData rejected: user=%+v err=%v", user, err)
	}
	if _, err := Verify(strings.Replace(raw, "test_user", "hacker", 1), token, now, 24*time.Hour); err == nil {
		t.Fatal("tampered initData accepted")
	}
	if _, err := Verify(raw, "wrong-token", now, 24*time.Hour); err == nil {
		t.Fatal("wrong bot token accepted")
	}
	if _, err := Verify(raw, token, now.Add(25*time.Hour), 24*time.Hour); err == nil {
		t.Fatal("expired initData accepted")
	}
	if _, err := Verify(raw+"&user=%7B%7D", token, now, 24*time.Hour); err == nil {
		t.Fatal("duplicate user accepted")
	}
	if _, err := Verify("", token, now, 24*time.Hour); err == nil {
		t.Fatal("missing initData accepted")
	}
}

func TestSignatureExcluded(t *testing.T) {
	now := time.Now()
	v := url.Values{"user": {`{"id":1}`}, "auth_date": {fmt.Sprint(now.Unix())}}
	raw := signedData("123:test", v)
	if _, err := Verify(raw+"&signature=not-used-for-bot-token", "123:test", now, time.Hour); err != nil {
		t.Fatalf("telegram third party signature should be excluded: %v", err)
	}
}
