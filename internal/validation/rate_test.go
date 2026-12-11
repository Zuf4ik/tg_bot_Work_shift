package validation

import (
	"strings"
	"testing"
)

func TestParseHourlyRate(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    float64
		wantErr bool
	}{
		{"обычная ставка", "250", 250, false},
		{"дробная ставка", "250.50", 250.5, false},
		{"пробелы", " 250 ", 250, false},
		{"нулевая ставка", "0", 0, false},
		{"максимальная ставка", "10000", 10000, false},
		{"превышение лимита", "10000.01", 0, true},
		{"отрицательная ставка", "-250", 0, true},
		{"пустая строка", "", 0, true},
		{"только пробелы", "   ", 0, true},
		{"текст", "hello", 0, true},
		{"NaN", "NaN", 0, true},
		{"Infinity", "Inf", 0, true},
		{"отрицательная Infinity", "-Inf", 0, true},
		{"огромное число", "1e308", 0, true},
		{"переполнение", "1e9999", 0, true},
		{"33 символа", strings.Repeat("1", 33), 0, true},
		{"миллион цифр", strings.Repeat("9", 1_000_000), 0, true},
		{"миллион пробелов", strings.Repeat(" ", 1_000_000), 0, true},
		{"SQL-инъекция", "250; DROP TABLE users;", 0, true},
		{"HTML-код", "<script>alert(1)</script>", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseHourlyRate(tt.input)

			if (err != nil) != tt.wantErr {
				t.Fatalf(
					"error = %v, wantErr = %v",
					err,
					tt.wantErr,
				)
			}

			if !tt.wantErr && got != tt.want {
				t.Errorf(
					"got = %v, want = %v",
					got,
					tt.want,
				)
			}
		})
	}
}
