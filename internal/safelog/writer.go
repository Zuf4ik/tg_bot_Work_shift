package safelog

import (
	"io"
	"net/url"
	"regexp"
	"strings"
)

// telegramTokenPattern скрывает токены в URL Telegram API.
var telegramTokenPattern = regexp.MustCompile(
	`(?i)bot[0-9]+(?::|%3a)[a-z0-9_-]+`,
)

type Writer struct {
	output io.Writer
	token  string
}

// NewWriter создаёт безопасный поток записи логов.
func NewWriter(output io.Writer, token string) *Writer {
	return &Writer{
		output: output,
		token:  token,
	}
}

func (w *Writer) Write(p []byte) (int, error) {
	message := string(p)

	// Скрываем токены в адресах Telegram API.
	message = telegramTokenPattern.ReplaceAllString(
		message,
		"bot[REDACTED]",
	)

	// Скрываем текущий токен, даже если он находится вне URL.
	if w.token != "" {
		message = strings.ReplaceAll(
			message,
			w.token,
			"[REDACTED]",
		)

		message = strings.ReplaceAll(
			message,
			url.QueryEscape(w.token),
			"[REDACTED]",
		)
	}

	n, err := io.WriteString(w.output, message)
	if err != nil {
		return 0, err
	}

	if n != len(message) {
		return 0, io.ErrShortWrite
	}

	return len(p), nil
}
