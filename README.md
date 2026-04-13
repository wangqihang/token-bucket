# Token Bucket 令牌桶限流器

[![Go Reference](https://pkg.go.dev/badge/github.com/yourusername/token-bucket.svg)](https://pkg.go.dev/github.com/yourusername/token-bucket)
[![Go Report Card](https://goreportcard.com/badge/github.com/yourusername/token-bucket)](https://goreportcard.com/report/github.com/yourusername/token-bucket)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

一个基于 Go 语言 channel 实现的高性能令牌桶限流器。该库为控制应用程序中的操作速率提供了一种简单而高效的方式。

## 项目用途

令牌桶算法是一种经典的限流算法，广泛应用于以下场景：

- **API 限流**：控制接口访问频率，防止服务被过载
- **爬虫速率控制**：限制爬虫请求速度，避免被封禁
- **消息队列消费**：控制消费者处理消息的速率
- **资源访问控制**：限制数据库连接、文件读写等资源的使用频率
- **防重放攻击**：限制重复请求的频率

## 功能特性

- 🚀 **高性能**：使用 Go channel 进行高效的令牌管理
- 🔒 **线程安全**：可安全地在多个 goroutine 中并发使用
- ⏱️ **灵活的获取方式**：支持阻塞、非阻塞和超时三种令牌获取方式
- 📊 **可观测性**：提供方法查看桶的当前状态
- 🧪 **完善的测试**：包含单元测试、并发测试和基准测试
- 📦 **零依赖**：仅使用 Go 标准库

## 安装

```bash
go get github.com/yourusername/token-bucket
```

## 快速开始

```go
package main

import (
    "fmt"
    "time"
    
    tokenbucket "github.com/yourusername/token-bucket"
)

func main() {
    // 创建一个令牌桶：每秒生成10个令牌，桶容量为5
    bucket := tokenbucket.New(100*time.Millisecond, 5)
    defer bucket.Stop()

    // 非阻塞方式获取令牌
    if bucket.Allow() {
        fmt.Println("请求被允许")
    } else {
        fmt.Println("被限流了")
    }
}
```

## 使用方法

### 1. 非阻塞获取令牌（Allow）

适用于需要立即返回结果的场景，如 HTTP API 限流：

```go
bucket := tokenbucket.New(200*time.Millisecond, 3)
defer bucket.Stop()

if bucket.Allow() {
    // 处理请求
} else {
    // 返回 429 Too Many Requests
}
```

### 2. 阻塞获取令牌（Wait）

适用于可以等待的场景，如后台任务：

```go
bucket := tokenbucket.New(100*time.Millisecond, 5)
defer bucket.Stop()

// 阻塞直到获取到令牌
bucket.Wait()
// 处理请求
```

### 3. 带超时的令牌获取（WaitTimeout）

适用于需要设置等待上限的场景：

```go
bucket := tokenbucket.New(100*time.Millisecond, 5)
defer bucket.Stop()

if bucket.WaitTimeout(500 * time.Millisecond) {
    // 在超时前获取到令牌，处理请求
} else {
    // 超时，处理超时逻辑
}
```

### 4. 并发使用

支持高并发场景：

```go
bucket := tokenbucket.New(50*time.Millisecond, 10)
defer bucket.Stop()

for i := 0; i < 100; i++ {
    go func() {
        if bucket.Allow() {
            // 处理请求
        }
    }()
}
```

## 实现原理

### 令牌桶算法工作机制

令牌桶算法按以下方式工作：

1. **令牌生成**：以固定速率向桶中添加令牌
2. **令牌消费**：每个请求必须获取一个令牌才能执行
3. **容量限制**：桶有最大容量限制，超出容量的令牌会被丢弃
4. **突发流量处理**：桶内积累的令牌允许一定程度的突发流量

```
┌─────────────────────────────────────┐
│           令牌桶 (Token Bucket)      │
│  ┌─────────────────────────────┐    │
│  │  ○ ○ ○ ○ ○                  │    │
│  │  令牌 (容量: 10)             │    │
│  └─────────────────────────────┘    │
│           ↑      ↓                  │
│    生产者      消费者                │
│   (10/秒)     (请求处理)             │
└─────────────────────────────────────┘
```

### 代码实现详解

#### 核心结构体

```go
type TokenBucket struct {
    tokens   chan struct{}  // 令牌通道（带缓冲channel）
    rate     time.Duration  // 令牌生成速率
    capacity int            // 桶的容量
    cancel   context.CancelFunc  // 用于停止令牌生成协程
    wg       sync.WaitGroup      // 等待协程结束
}
```

#### 令牌生成器

使用独立的 goroutine 定时生成令牌：

```go
func (tb *TokenBucket) producer(ctx context.Context) {
    ticker := time.NewTicker(tb.rate)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():  // 接收停止信号
            return
        case <-ticker.C:    // 定时触发
            select {
            case tb.tokens <- struct{}{}:  // 放入令牌
            default:                        // 桶满时丢弃
            }
        }
    }
}
```

#### 为什么选择 Channel

- **线程安全**：Channel 天然支持并发安全，无需额外锁
- **阻塞特性**：支持阻塞和非阻塞操作
- **性能优异**：Go 的 channel 实现经过高度优化
- **语义清晰**：`send` 和 `receive` 操作直观表达令牌的生产和消费

## API 参考

### 创建令牌桶

```go
func New(rate time.Duration, capacity int) *TokenBucket
```

- `rate`：令牌生成的时间间隔（如 100ms 表示每秒 10 个）
- `capacity`：桶能容纳的最大令牌数

### 方法列表

| 方法 | 说明 |
|------|------|
| `Allow()` | 非阻塞尝试获取令牌，成功返回 `true` |
| `Wait()` | 阻塞等待直到获取到令牌 |
| `WaitTimeout(timeout)` | 带超时的令牌获取，超时返回 `false` |
| `Available()` | 返回当前可用的令牌数量 |
| `Capacity()` | 返回桶的最大容量 |
| `Rate()` | 返回令牌生成速率 |
| `Stop()` | 停止令牌生成器并释放资源 |

## 测试

运行测试套件：

```bash
# 运行单元测试
go test -v

# 运行基准测试
go test -bench=.

# 使用竞争检测器运行
go test -race
```

### 基准测试结果

```
BenchmarkAllow-8        100000000       10.2 ns/op
BenchmarkWait-8         50000000        25.4 ns/op
```

## 完整示例

查看 [example](example/) 目录获取完整的工作示例：

```bash
cd example
go run main.go
```

示例输出：
```
=== Token Bucket Rate Limiter Demo ===

Example 1: 非阻塞令牌获取 (Allow)
------------------------------------------------
请求 1: ✓ 获取令牌成功 (可用: 2)
请求 2: ✓ 获取令牌成功 (可用: 1)
请求 3: ✓ 获取令牌成功 (可用: 0)
请求 4: ✗ 被限流 (可用: 0)

Example 2: 阻塞令牌获取 (Wait)
--------------------------------------------
正在阻塞等待获取令牌...
请求 1: ✓ 获取令牌耗时 0s
请求 2: ✓ 获取令牌耗时 500ms
请求 3: ✓ 获取令牌耗时 501ms
```

## 贡献指南

欢迎提交 Pull Request！对于重大变更，请先开 issue 讨论您想要改变的内容。

1. Fork 本仓库
2. 创建您的功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交您的更改 (`git commit -m 'Add some amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 打开一个 Pull Request

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 致谢

- 灵感来源于经典的 [Token Bucket](https://en.wikipedia.org/wiki/Token_bucket) 算法
- 使用 Go 强大的并发原语构建

---

⭐ 如果觉得这个项目有用，请考虑给它一个 star！
