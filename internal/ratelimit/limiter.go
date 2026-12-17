package ratelimit

import (
	"math"
	"sync"
	"time"
)

type bucket struct {
	tokens   float64
	lastSeen time.Time
}

type Limiter struct {
	mu sync.Mutex

	buckets map[int64]bucket

	rate    float64
	burst   float64
	maxKeys int
	idleTTL time.Duration
	lastGC  time.Time
}

// New создаёт ограничитель запросов.
// rate — количество запросов в секунду.
// burst — максимальное количество накопленных запросов.
func New(rate float64, burst, maxKeys int) *Limiter {
	if rate <= 0 ||
		math.IsNaN(rate) ||
		math.IsInf(rate, 0) ||
		burst <= 0 ||
		maxKeys <= 0 {
		panic("некорректная конфигурация rate limiter")
	}

	return &Limiter{
		buckets: make(map[int64]bucket),
		rate:    rate,
		burst:   float64(burst),
		maxKeys: maxKeys,
		idleTTL: 5 * time.Minute,
	}
}

// Allow проверяет, доступен ли следующий запрос.
func (l *Limiter) Allow(key int64) (bool, time.Duration) {
	return l.allowAt(key, time.Now())
}

func (l *Limiter) allowAt(
	key int64,
	now time.Time,
) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.cleanup(now)

	b, exists := l.buckets[key]

	if !exists {
		// Ограничиваем потребление памяти.
		if len(l.buckets) >= l.maxKeys {
			return false, time.Minute
		}

		b = bucket{
			tokens:   l.burst,
			lastSeen: now,
		}
	}

	elapsed := now.Sub(b.lastSeen).Seconds()

	if elapsed > 0 {
		b.tokens = math.Min(
			l.burst,
			b.tokens+elapsed*l.rate,
		)

		b.lastSeen = now
	}

	if b.tokens < 1 {
		l.buckets[key] = b

		retry := math.Ceil(
			(1 - b.tokens) / l.rate,
		)

		return false, time.Duration(retry) * time.Second
	}

	b.tokens--

	l.buckets[key] = b

	return true, 0
}

// cleanup удаляет давно неиспользуемые записи.
// Вызывается только при поступлении запросов.
func (l *Limiter) cleanup(now time.Time) {
	if now.Sub(l.lastGC) < time.Minute {
		return
	}

	for key, b := range l.buckets {
		if now.Sub(b.lastSeen) >= l.idleTTL {
			delete(l.buckets, key)
		}
	}

	l.lastGC = now
}
