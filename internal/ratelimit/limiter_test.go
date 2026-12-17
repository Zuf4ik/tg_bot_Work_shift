package ratelimit

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLimiterAllowsRequests(t *testing.T) {
	l := New(1, 3, 100)

	now := time.Now()

	for i := 0; i < 3; i++ {
		ok, _ := l.allowAt(1, now)

		if !ok {
			t.Fatalf("запрос %d отклонён", i+1)
		}
	}

	ok, retry := l.allowAt(1, now)

	if ok {
		t.Fatal("четвёртый запрос должен быть отклонён")
	}

	if retry != time.Second {
		t.Fatalf("некорректный Retry-After: %v", retry)
	}
}

func TestLimiterRefill(t *testing.T) {
	l := New(1, 1, 100)

	now := time.Now()

	l.allowAt(1, now)

	ok, _ := l.allowAt(
		1,
		now.Add(500*time.Millisecond),
	)

	if ok {
		t.Fatal("лимит ещё не восстановлен")
	}

	ok, _ = l.allowAt(
		1,
		now.Add(time.Second),
	)

	if !ok {
		t.Fatal("лимит должен восстановиться")
	}
}

func TestLimiterSeparateUsers(t *testing.T) {
	l := New(1, 1, 100)

	now := time.Now()

	l.allowAt(1, now)

	ok, _ := l.allowAt(2, now)

	if !ok {
		t.Fatal("пользователи должны иметь отдельные лимиты")
	}
}

func TestLimiterMemoryLimit(t *testing.T) {
	l := New(1, 1, 2)

	now := time.Now()

	l.allowAt(1, now)
	l.allowAt(2, now)

	ok, _ := l.allowAt(3, now)

	if ok {
		t.Fatal("превышен лимит записей")
	}

	if len(l.buckets) != 2 {
		t.Fatal("некорректное количество записей")
	}
}

func TestLimiterCleanup(t *testing.T) {
	l := New(1, 1, 2)

	now := time.Now()

	l.allowAt(1, now)
	l.allowAt(2, now)

	ok, _ := l.allowAt(
		3,
		now.Add(6*time.Minute),
	)

	if !ok {
		t.Fatal("старые записи должны быть удалены")
	}

	if len(l.buckets) != 1 {
		t.Fatal("очистка записей не выполнена")
	}
}

func TestLimiterConcurrentRequests(t *testing.T) {
	l := New(1, 10, 100)

	var wg sync.WaitGroup
	var allowed atomic.Int32

	now := time.Now()

	for i := 0; i < 100; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			ok, _ := l.allowAt(1, now)

			if ok {
				allowed.Add(1)
			}
		}()
	}

	wg.Wait()

	if allowed.Load() != 10 {
		t.Fatalf(
			"ожидалось 10 запросов, получено %d",
			allowed.Load(),
		)
	}
}
