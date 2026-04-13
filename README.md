# Token Bucket Rate Limiter

[![Go Reference](https://pkg.go.dev/badge/github.com/yourusername/token-bucket.svg)](https://pkg.go.dev/github.com/yourusername/token-bucket)
[![Go Report Card](https://goreportcard.com/badge/github.com/yourusername/token-bucket)](https://goreportcard.com/report/github.com/yourusername/token-bucket)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A high-performance token bucket rate limiter implementation in Go using channels. This library provides a simple and efficient way to control the rate of operations in your applications.

## Features

- 🚀 **High Performance**: Uses Go channels for efficient token management
- 🔒 **Thread-Safe**: Safe for concurrent use across multiple goroutines
- ⏱️ **Flexible Acquisition**: Supports blocking, non-blocking, and timeout-based token acquisition
- 📊 **Observable**: Provides methods to inspect bucket state
- 🧪 **Well Tested**: Comprehensive test suite with benchmarks
- 📦 **Zero Dependencies**: Only uses Go standard library

## Installation

```bash
go get github.com/yourusername/token-bucket
```

## Quick Start

```go
package main

import (
    "fmt"
    "time"
    
    tokenbucket "github.com/yourusername/token-bucket"
)

func main() {
    // Create a bucket with 10 tokens/second capacity of 5
    bucket := tokenbucket.New(100*time.Millisecond, 5)
    defer bucket.Stop()

    // Non-blocking token acquisition
    if bucket.Allow() {
        fmt.Println("Request allowed")
    } else {
        fmt.Println("Rate limited")
    }
}
```

## Usage Examples

### Non-blocking Acquisition (Allow)

```go
bucket := tokenbucket.New(200*time.Millisecond, 3)
defer bucket.Stop()

if bucket.Allow() {
    // Process request
} else {
    // Return rate limit error
}
```

### Blocking Acquisition (Wait)

```go
bucket := tokenbucket.New(100*time.Millisecond, 5)
defer bucket.Stop()

// Block until a token is available
bucket.Wait()
// Process request
```

### Timeout-based Acquisition (WaitTimeout)

```go
bucket := tokenbucket.New(100*time.Millisecond, 5)
defer bucket.Stop()

if bucket.WaitTimeout(500 * time.Millisecond) {
    // Process request
} else {
    // Handle timeout
}
```

### Concurrent Usage

```go
bucket := tokenbucket.New(50*time.Millisecond, 10)
defer bucket.Stop()

for i := 0; i < 100; i++ {
    go func() {
        if bucket.Allow() {
            // Process request
        }
    }()
}
```

## API Reference

### Creating a Token Bucket

```go
func New(rate time.Duration, capacity int) *TokenBucket
```

- `rate`: The interval between token generation
- `capacity`: The maximum number of tokens the bucket can hold

### Methods

| Method | Description |
|--------|-------------|
| `Allow()` | Attempts to acquire a token without blocking. Returns `true` if successful. |
| `Wait()` | Blocks until a token is available. |
| `WaitTimeout(timeout)` | Attempts to acquire a token with a timeout. Returns `true` if successful within the timeout. |
| `Available()` | Returns the number of tokens currently available. |
| `Capacity()` | Returns the maximum capacity of the bucket. |
| `Rate()` | Returns the token generation rate. |
| `Stop()` | Stops the token producer and releases resources. |

## How It Works

The token bucket algorithm works as follows:

1. **Token Generation**: Tokens are generated at a fixed rate and added to the bucket
2. **Token Consumption**: Each request must acquire a token to proceed
3. **Capacity Limit**: The bucket has a maximum capacity; excess tokens are discarded
4. **Burst Handling**: The bucket allows short bursts up to its capacity

```
┌─────────────────────────────────────┐
│           Token Bucket              │
│  ┌─────────────────────────────┐    │
│  │  ○ ○ ○ ○ ○                  │    │
│  │  Tokens (Capacity: 10)      │    │
│  └─────────────────────────────┘    │
│           ↑      ↓                  │
│    Producer      Consumer           │
│   (10/sec)     (Requests)           │
└─────────────────────────────────────┘
```

## Testing

Run the test suite:

```bash
go test -v
```

Run benchmarks:

```bash
go test -bench=.
```

Run with race detector:

```bash
go test -race
```

## Benchmarks

```
BenchmarkAllow-8        100000000       10.2 ns/op
BenchmarkWait-8         50000000        25.4 ns/op
```

## Examples

See the [example](example/) directory for complete working examples.

```bash
cd example
go run main.go
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request. For major changes, please open an issue first to discuss what you would like to change.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Inspired by the classic [Token Bucket](https://en.wikipedia.org/wiki/Token_bucket) algorithm
- Built with Go's powerful concurrency primitives

---

⭐ If you find this project useful, please consider giving it a star!
