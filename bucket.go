// Package tokenbucket provides a token bucket rate limiter implementation using Go channels.
// It supports non-blocking, blocking, and timeout-based token acquisition.
package token_bucket

import (
	"context"
	"sync"
	"time"
)

// TokenBucket is a rate limiter based on the token bucket algorithm.
// It uses a buffered channel to store tokens and supports concurrent access.
type TokenBucket struct {
	tokens   chan struct{}
	rate     time.Duration
	capacity int
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

// New creates a new TokenBucket with the specified rate and capacity.
//
// Parameters:
//   - rate: The interval between token generation (e.g., 200ms means 5 tokens/second)
//   - capacity: The maximum number of tokens the bucket can hold
//
// Returns:
//   - A pointer to the initialized TokenBucket
//
// Example:
//
//	bucket := tokenbucket.New(200*time.Millisecond, 10)
//	defer bucket.Stop()
func New(rate time.Duration, capacity int) *TokenBucket {
	ctx, cancel := context.WithCancel(context.Background())
	tb := &TokenBucket{
		tokens:   make(chan struct{}, capacity),
		rate:     rate,
		capacity: capacity,
		cancel:   cancel,
	}

	// Fill the bucket initially
	for i := 0; i < capacity; i++ {
		tb.tokens <- struct{}{}
	}

	// Start token producer
	tb.wg.Add(1)
	go tb.producer(ctx)

	return tb
}

// producer generates tokens at the specified rate.
// It runs in a separate goroutine and stops when the context is cancelled.
func (tb *TokenBucket) producer(ctx context.Context) {
	defer tb.wg.Done()
	ticker := time.NewTicker(tb.rate)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			select {
			case tb.tokens <- struct{}{}:
				// Token added successfully
			default:
				// Bucket is full, discard the token
			}
		}
	}
}

// Allow attempts to acquire a token without blocking.
// Returns true if a token was acquired, false otherwise.
func (tb *TokenBucket) Allow() bool {
	select {
	case <-tb.tokens:
		return true
	default:
		return false
	}
}

// Wait blocks until a token is acquired.
func (tb *TokenBucket) Wait() {
	<-tb.tokens
}

// WaitTimeout attempts to acquire a token with a timeout.
// Returns true if a token was acquired within the timeout, false otherwise.
func (tb *TokenBucket) WaitTimeout(timeout time.Duration) bool {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	select {
	case <-tb.tokens:
		return true
	case <-ctx.Done():
		return false
	}
}

// Available returns the number of tokens currently available in the bucket.
func (tb *TokenBucket) Available() int {
	return len(tb.tokens)
}

// Capacity returns the maximum capacity of the bucket.
func (tb *TokenBucket) Capacity() int {
	return tb.capacity
}

// Rate returns the token generation rate.
func (tb *TokenBucket) Rate() time.Duration {
	return tb.rate
}

// Stop stops the token producer and releases resources.
// It is safe to call Stop multiple times.
func (tb *TokenBucket) Stop() {
	tb.cancel()
	tb.wg.Wait()
	close(tb.tokens)
}
