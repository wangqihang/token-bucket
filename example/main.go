// This example demonstrates how to use the tokenbucket package
// to implement rate limiting in a concurrent application.
package main

import (
	"fmt"
	"sync"
	"time"

	tokenbucket "github.com/yourusername/token-bucket"
)

func main() {
	fmt.Println("=== Token Bucket Rate Limiter Demo ===")
	fmt.Println()

	// Example 1: Basic usage with Allow()
	basicExample()

	// Example 2: Blocking wait with Wait()
	blockingExample()

	// Example 3: Timeout-based acquisition
	timeoutExample()

	// Example 4: Concurrent requests simulation
	concurrentExample()
}

// basicExample demonstrates non-blocking token acquisition
func basicExample() {
	fmt.Println("Example 1: Non-blocking token acquisition (Allow)")
	fmt.Println("------------------------------------------------")

	// Create a bucket: 5 tokens/second, capacity of 3
	bucket := tokenbucket.New(200*time.Millisecond, 3)
	defer bucket.Stop()

	// Try to acquire tokens
	for i := 1; i <= 5; i++ {
		if bucket.Allow() {
			fmt.Printf("Request %d: ✓ Token acquired (available: %d)\n", i, bucket.Available())
		} else {
			fmt.Printf("Request %d: ✗ Rate limited (available: %d)\n", i, bucket.Available())
		}
	}
	fmt.Println()
}

// blockingExample demonstrates blocking token acquisition
func blockingExample() {
	fmt.Println("Example 2: Blocking token acquisition (Wait)")
	fmt.Println("--------------------------------------------")

	// Create a bucket: 2 tokens/second, capacity of 1
	bucket := tokenbucket.New(500*time.Millisecond, 1)
	defer bucket.Stop()

	fmt.Println("Acquiring tokens with blocking wait...")

	for i := 1; i <= 3; i++ {
		start := time.Now()
		bucket.Wait()
		elapsed := time.Since(start)
		fmt.Printf("Request %d: ✓ Token acquired after %v\n", i, elapsed.Round(time.Millisecond))
	}
	fmt.Println()
}

// timeoutExample demonstrates timeout-based token acquisition
func timeoutExample() {
	fmt.Println("Example 3: Timeout-based acquisition (WaitTimeout)")
	fmt.Println("--------------------------------------------------")

	// Create a bucket: 1 token/second, capacity of 1
	bucket := tokenbucket.New(1*time.Second, 1)
	defer bucket.Stop()

	// First request should succeed immediately
	if bucket.WaitTimeout(100 * time.Millisecond) {
		fmt.Println("Request 1: ✓ Token acquired immediately")
	}

	// Second request should timeout (bucket empty)
	start := time.Now()
	if !bucket.WaitTimeout(300 * time.Millisecond) {
		elapsed := time.Since(start)
		fmt.Printf("Request 2: ✗ Timeout after %v (bucket empty)\n", elapsed.Round(time.Millisecond))
	}

	// Wait for refill and try again
	time.Sleep(1 * time.Second)
	if bucket.WaitTimeout(100 * time.Millisecond) {
		fmt.Println("Request 3: ✓ Token acquired after refill")
	}
	fmt.Println()
}

// concurrentExample demonstrates handling concurrent requests
func concurrentExample() {
	fmt.Println("Example 4: Concurrent requests simulation")
	fmt.Println("-----------------------------------------")

	// Create a bucket: 10 tokens/second, capacity of 5
	bucket := tokenbucket.New(100*time.Millisecond, 5)
	defer bucket.Stop()

	const numRequests = 20
	var wg sync.WaitGroup

	fmt.Printf("Sending %d concurrent requests (rate: 10/sec, capacity: 5)...\n", numRequests)

	var successCount, failCount int
	var mu sync.Mutex

	start := time.Now()
	for i := 1; i <= numRequests; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			if bucket.WaitTimeout(2 * time.Second) {
				mu.Lock()
				successCount++
				mu.Unlock()
				fmt.Printf("Request %2d: ✓ Processed\n", id)
			} else {
				mu.Lock()
				failCount++
				mu.Unlock()
				fmt.Printf("Request %2d: ✗ Rejected (timeout)\n", id)
			}
		}(i)
	}

	wg.Wait()
	elapsed := time.Since(start)

	fmt.Println()
	fmt.Printf("Results: %d successful, %d failed\n", successCount, failCount)
	fmt.Printf("Total time: %v\n", elapsed.Round(time.Millisecond))
}
