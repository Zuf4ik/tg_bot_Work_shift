package service

import (
	"math"
	"testing"
	"time"

	"tg_bot/model"
)

func TestCalculateSalaryNormalShift(t *testing.T) {
	shift := model.Shift{
		StartTime:  time.Date(2026, 9, 28, 10, 0, 0, 0, time.Local),
		EndTime:    time.Date(2026, 9, 28, 18, 0, 0, 0, time.Local),
		Break:      0,
		HourlyRate: 250,
	}

	salary, err := CalculateSalary(shift)

	if err != nil {
		t.Fatal(err)
	}

	expected := 2000.0

	if math.Abs(salary-expected) > 0.001 {
		t.Errorf("ожидалось %.2f, получено %.2f", expected, salary)
	}
}

func TestCalculateSalaryNightUntilSeven(t *testing.T) {
	shift := model.Shift{
		StartTime:  time.Date(2026, 9, 28, 6, 0, 0, 0, time.Local),
		EndTime:    time.Date(2026, 9, 28, 7, 0, 0, 0, time.Local),
		Break:      0,
		HourlyRate: 250,
	}

	salary, err := CalculateSalary(shift)
	if err != nil {
		t.Fatal(err)
	}

	expected := 325.0 // 1 час × 250 ₽ × 1.3

	if math.Abs(salary-expected) > 0.001 {
		t.Errorf("ожидалось %.2f, получено %.2f", expected, salary)
	}
}

func TestCalculateSalaryMixedShift(t *testing.T) {
	shift := model.Shift{
		StartTime:  time.Date(2026, 9, 28, 20, 0, 0, 0, time.Local),
		EndTime:    time.Date(2026, 9, 29, 2, 0, 0, 0, time.Local),
		Break:      0,
		HourlyRate: 250,
	}

	salary, err := CalculateSalary(shift)

	if err != nil {
		t.Fatal(err)
	}

	// 20:00–22:00: 2 × 250 = 500
	// 22:00–00:00: 2 × 250 × 1.2 = 600
	// 00:00–02:00: 2 × 250 × 1.3 = 650
	//
	// Итого: 1750
	expected := 1750.0

	if math.Abs(salary-expected) > 0.001 {
		t.Errorf("ожидалось %.2f, получено %.2f", expected, salary)
	}
}

func TestCalculateSalaryWithBreak(t *testing.T) {
	shift := model.Shift{
		StartTime:  time.Date(2026, 9, 28, 10, 0, 0, 0, time.Local),
		EndTime:    time.Date(2026, 9, 28, 20, 0, 0, 0, time.Local),
		Break:      1 * time.Hour,
		HourlyRate: 250,
	}

	salary, err := CalculateSalary(shift)

	if err != nil {
		t.Fatal(err)
	}

	// 10 часов смены - 1 час перерыва = 9 оплачиваемых часов.
	// 9 × 250 = 2250
	expected := 2250.0

	if math.Abs(salary-expected) > 0.001 {
		t.Errorf("ожидалось %.2f, получено %.2f", expected, salary)
	}
}

func TestCalculateHours(t *testing.T) {
	shift := model.Shift{
		StartTime:  time.Date(2026, 9, 28, 10, 0, 0, 0, time.Local),
		EndTime:    time.Date(2026, 9, 28, 20, 0, 0, 0, time.Local),
		Break:      1 * time.Hour,
		HourlyRate: 250,
	}

	hours, err := CalculateHours(shift)

	if err != nil {
		t.Fatal(err)
	}

	expected := 9.0

	if hours != expected {
		t.Errorf("ожидалось %.2f, получено %.2f", expected, hours)
	}
}

func TestCalculateHoursInvalidBreak(t *testing.T) {
	shift := model.Shift{
		StartTime: time.Date(2026, 9, 28, 10, 0, 0, 0, time.Local),
		EndTime:   time.Date(2026, 9, 28, 20, 0, 0, 0, time.Local),
		Break:     11 * time.Hour,
	}

	_, err := CalculateHours(shift)

	if err == nil {
		t.Error("ожидалась ошибка из-за слишком большого перерыва")
	}
}

func TestCalculateSalaryInvalidRate(t *testing.T) {
	shift := model.Shift{
		StartTime:  time.Date(2026, 9, 28, 10, 0, 0, 0, time.Local),
		EndTime:    time.Date(2026, 9, 28, 18, 0, 0, 0, time.Local),
		Break:      0,
		HourlyRate: -250,
	}

	_, err := CalculateSalary(shift)

	if err == nil {
		t.Error("ожидалась ошибка из-за отрицательной ставки")
	}
}

func TestCalculateHoursInvalidTime(t *testing.T) {
	shift := model.Shift{
		StartTime: time.Date(2026, 9, 28, 20, 0, 0, 0, time.Local),
		EndTime:   time.Date(2026, 9, 28, 18, 0, 0, 0, time.Local),
		Break:     0,
	}

	_, err := CalculateHours(shift)

	if err == nil {
		t.Error("ожидалась ошибка из-за некорректного времени смены")
	}
}

func TestCalculateSalaryNegativeBreak(t *testing.T) {
	shift := model.Shift{
		StartTime:  time.Date(2026, 9, 28, 10, 0, 0, 0, time.Local),
		EndTime:    time.Date(2026, 9, 28, 18, 0, 0, 0, time.Local),
		Break:      -1 * time.Hour,
		HourlyRate: 250,
	}

	_, err := CalculateSalary(shift)

	if err == nil {
		t.Error("ожидалась ошибка из-за отрицательного перерыва")
	}
}

func TestCalculateSalaryNightBoundary(t *testing.T) {
	shift := model.Shift{
		StartTime:  time.Date(2026, 9, 28, 21, 0, 0, 0, time.Local),
		EndTime:    time.Date(2026, 9, 28, 23, 0, 0, 0, time.Local),
		HourlyRate: 250,
	}

	salary, err := CalculateSalary(shift)
	if err != nil {
		t.Fatal(err)
	}

	// 21:00–22:00: 250 ₽
	// 22:00–23:00: 250 × 1.2 = 300 ₽
	// Итого: 550 ₽
	expected := 550.0
	if math.Abs(salary-expected) > 0.001 {
		t.Errorf("ожидалось %.2f, получено %.2f", expected, salary)
	}
}

func TestCalculateSalaryBreakEqualsShiftDuration(t *testing.T) {
	start := time.Date(
		2026, 12, 12, 9, 0, 0, 0, time.UTC,
	)

	shift := model.Shift{
		StartTime:  start,
		EndTime:    start.Add(4 * time.Hour),
		Break:      4 * time.Hour,
		HourlyRate: 250,
	}

	_, err := CalculateSalary(shift)

	if err == nil {
		t.Fatal("ожидалась ошибка: перерыв равен длительности смены")
	}
}

func TestCalculateSalaryBreakLongerThanShift(t *testing.T) {
	shift := model.Shift{
		StartTime:  time.Date(2026, 9, 28, 10, 0, 0, 0, time.Local),
		EndTime:    time.Date(2026, 9, 28, 18, 0, 0, 0, time.Local),
		Break:      9 * time.Hour,
		HourlyRate: 250,
	}

	if _, err := CalculateSalary(shift); err == nil {
		t.Error("ожидалась ошибка, если перерыв длиннее смены")
	}
}

func TestCalculateSalaryEndBeforeStart(t *testing.T) {
	shift := model.Shift{
		StartTime:  time.Date(2026, 9, 28, 20, 0, 0, 0, time.Local),
		EndTime:    time.Date(2026, 9, 28, 18, 0, 0, 0, time.Local),
		HourlyRate: 250,
	}

	if _, err := CalculateSalary(shift); err == nil {
		t.Error("ожидалась ошибка, если окончание смены раньше начала")
	}
}

func TestCalculateSalaryRateAboveLimit(t *testing.T) {
	shift := model.Shift{
		StartTime:  time.Date(2026, 9, 28, 10, 0, 0, 0, time.Local),
		EndTime:    time.Date(2026, 9, 28, 18, 0, 0, 0, time.Local),
		Break:      0,
		HourlyRate: 10001,
	}

	if _, err := CalculateSalary(shift); err == nil {
		t.Error("ожидалась ошибка при ставке выше 10000")
	}
}

func TestCalculateSalaryRateAtLimit(t *testing.T) {
	shift := model.Shift{
		StartTime:  time.Date(2026, 9, 28, 10, 0, 0, 0, time.Local),
		EndTime:    time.Date(2026, 9, 28, 18, 0, 0, 0, time.Local),
		Break:      0,
		HourlyRate: 10000,
	}

	if _, err := CalculateSalary(shift); err != nil {
		t.Fatalf("ставка 10000 должна допускаться, получена ошибка: %v", err)
	}
}

func TestCalculateSalaryFullNight(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Yekaterinburg")
	if err != nil {
		t.Fatal(err)
	}

	shift := model.Shift{
		StartTime:  time.Date(2026, 11, 10, 22, 0, 0, 0, loc),
		EndTime:    time.Date(2026, 11, 11, 7, 0, 0, 0, loc),
		Break:      0,
		HourlyRate: 250,
	}

	salary, err := CalculateSalary(shift)
	if err != nil {
		t.Fatal(err)
	}

	// 22:00–00:00: 2 × 250 × 1.2 = 600
	// 00:00–07:00: 7 × 250 × 1.3 = 2275
	// Итого: 2875 ₽
	expected := 2875.0

	if math.Abs(salary-expected) > 0.001 {
		t.Errorf(
			"ожидалось %.2f, получено %.2f",
			expected,
			salary,
		)
	}
}

func TestCalculateHoursRejectsNegativeBreak(t *testing.T) {
	shift := model.Shift{
		StartTime: time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 11, 20, 17, 0, 0, 0, time.UTC),
		Break:     -15 * time.Minute,
	}
	if _, err := CalculateHours(shift); err == nil {
		t.Fatal("отрицательный перерыв должен отклоняться")
	}
}

func TestCalculateHoursRejectsZeroDuration(t *testing.T) {
	at := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	shift := model.Shift{StartTime: at, EndTime: at}
	if _, err := CalculateHours(shift); err == nil {
		t.Fatal("нулевая длительность смены должна отклоняться")
	}
}

func TestCalculateSalaryRejectsNonFiniteRate(t *testing.T) {
	at := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	for _, rate := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		shift := model.Shift{StartTime: at, EndTime: at.Add(8 * time.Hour), HourlyRate: rate}
		if _, err := CalculateSalary(shift); err == nil {
			t.Errorf("неконечная ставка %v должна отклоняться", rate)
		}
	}
}

func TestCalculateSalaryAcrossAllIntervals(t *testing.T) {
	location := time.FixedZone("Ufa", 5*60*60)

	start := time.Date(
		2026, 12, 12, 20, 0, 0, 0, location,
	)

	shift := model.Shift{
		StartTime:  start,
		EndTime:    start.Add(12 * time.Hour),
		Break:      time.Hour,
		HourlyRate: 250,
	}

	got, err := CalculateSalary(shift)
	if err != nil {
		t.Fatal(err)
	}

	const want = 3375.0

	if got < want-0.01 || got > want+0.01 {
		t.Errorf("got = %.2f, want = %.2f", got, want)
	}
}

func BenchmarkCalculateSalary(b *testing.B) {
	start := time.Date(
		2026, 12, 12, 20, 0, 0, 0, time.UTC,
	)

	shift := model.Shift{
		StartTime:  start,
		EndTime:    start.Add(24 * time.Hour),
		Break:      time.Hour,
		HourlyRate: 250,
	}

	b.ReportAllocs()
	b.ResetTimer()

	for b.Loop() {
		_, err := CalculateSalary(shift)

		if err != nil {
			b.Fatal(err)
		}
	}
}
