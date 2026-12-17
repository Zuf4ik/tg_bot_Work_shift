package safelog

import (
	"bytes"
	"errors"
	"log"
	"net/url"
	"strings"
	"testing"
)

func TestWriterRedactsToken(t *testing.T) {
	const token = "123456:fake-test-token"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "TelegramURL",
			input: "https://api.telegram.org/bot" + token + "/getUpdates",
			want:  "https://api.telegram.org/bot[REDACTED]/getUpdates",
		},
		{
			name:  "RawToken",
			input: "token=" + token,
			want:  "token=[REDACTED]",
		},
		{
			name:  "EncodedToken",
			input: "token=" + url.QueryEscape(token),
			want:  "token=[REDACTED]",
		},
		{
			name:  "OtherTelegramToken",
			input: "https://api.telegram.org/bot987654:another-fake-token/sendMessage",
			want:  "https://api.telegram.org/bot[REDACTED]/sendMessage",
		},
		{
			name:  "MultipleTokens",
			input: token + " " + token,
			want:  "[REDACTED] [REDACTED]",
		},
		{
			name:  "NormalMessage",
			input: "Бот успешно запущен",
			want:  "Бот успешно запущен",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer

			writer := NewWriter(&output, token)

			n, err := writer.Write([]byte(tt.input))
			if err != nil {
				t.Fatal(err)
			}

			if n != len(tt.input) {
				t.Fatal("некорректное количество записанных байтов")
			}

			if output.String() != tt.want {
				t.Fatalf(
					"got %q, want %q",
					output.String(),
					tt.want,
				)
			}
		})
	}
}

func TestLoggerRedactsNetworkError(t *testing.T) {
	const token = "123456:fake-test-token"

	var output bytes.Buffer

	logger := log.New(
		NewWriter(&output, token),
		"",
		0,
	)

	err := &url.Error{
		Op:  "Post",
		URL: "https://api.telegram.org/bot" + token + "/getUpdates",
		Err: errors.New("connection timeout"),
	}

	logger.Println("Telegram network error:", err)

	result := output.String()

	if strings.Contains(result, token) {
		t.Fatal("токен попал в журнал")
	}

	if !strings.Contains(result, "[REDACTED]") {
		t.Fatal("токен не замаскирован")
	}

	if !strings.Contains(result, "connection timeout") {
		t.Fatal("информация о сетевой ошибке потеряна")
	}
}
