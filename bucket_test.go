package token_bucket

import (
	"sync"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	tb := New(100*time.Millisecond, 5)
	defer tb.Stop()

	if tb.Capacity() != 5 {
		t.Errorf("expected capacity 5, got %d", tb.Capacity())
	}

	if tb.Rate() != 100*time.Millisecond {
		t.Errorf("expected rate 100ms, got %v", tb.Rate())
	}

	// Bucket should be full initially
	if tb.Available() != 5 {
		t.Errorf("expected 5 available tokens, got %d", tb.Available())
	}
}

func TestAllow(t *testing.T) {
	tb := New(1*time.Second, 2)
	defer tb.Stop()

	// Should be able to acquire 2 tokens immediately
	if !tb.Allow() {
		t.Error("expected to acquire first token")
	}
	if !tb.Allow() {
		t.Error("expected to acquire second token")
	}

	// Third token should fail (bucket empty)
	if tb.Allow() {
		t.Error("expected to fail acquiring third token")
	}

	if tb.Available() != 0 {
		t.Errorf("expected 0 available tokens, got %d", tb.Available())
	}
}

func TestWait(t *testing.T) {
	tb := New(50*time.Millisecond, 1)
	defer tb.Stop()

	// Consume the initial token
	tb.Allow()

	// Wait for new token
	start := time.Now()
	tb.Wait()
	elapsed := time.Since(start)

	// Should have waited approximately 50ms
	if elapsed < 40*time.Millisecond || elapsed > 100*time.Millisecond {
		t.Errorf("wait time out of range: %v", elapsed)
	}
}

func TestWaitTimeout(t *testing.T) {
	tb := New(100*time.Millisecond, 1)
	defer tb.Stop()

	// Consume the initial token
	tb.Allow()

	// Try to acquire with short timeout (should fail)
	if tb.WaitTimeout(50 * time.Millisecond) {
		t.Error("expected timeout")
	}

	// Wait for token generation and try again
	time.Sleep(150 * time.Millisecond)
	if !tb.WaitTimeout(100 * time.Millisecond) {
		t.Error("expected to acquire token after waiting")
	}
}

func TestConcurrentAccess(t *testing.T) {
	tb := New(10*time.Millisecond, 10)
	defer tb.Stop()

	const numGoroutines = 100
	var wg sync.WaitGroup
	var successCount int64
	var mu sync.Mutex

	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			if tb.Allow() {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	// At most 10 tokens should be acquired initially
	if successCount > 10 {
		t.Errorf("expected at most 10 successes, got %d", successCount)
	}
}

func TestTokenRefill(t *testing.T) {
	tb := New(50*time.Millisecond, 1)
	defer tb.Stop()

	// Consume the initial token
	tb.Allow()

	// Wait for refill
	time.Sleep(60 * time.Millisecond)

	// Should be able to acquire again
	if !tb.Allow() {
		t.Error("expected to acquire token after refill")
	}
}

func BenchmarkAllow(b *testing.B) {
	tb := New(1*time.Microsecond, 1000)
	defer tb.Stop()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			tb.Allow()
		}
	})
}

func BenchmarkWait(b *testing.B) {
	tb := New(1*time.Microsecond, 1000)
	defer tb.Stop()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			tb.Wait()
		}
	})
}
