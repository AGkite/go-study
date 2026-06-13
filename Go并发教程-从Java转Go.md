# Go 并发专章：从 Java 转 Go（系统深入 · 可手敲）

> 前置：建议先读完 [Go语法教程-从Java转Go.md](./Go语法教程-从Java转Go.md) 中的变量、函数、slice、error、defer 等章节。
>
> 本文系统讲解 Go 并发模型：**goroutine、channel、sync 包、context、常见模式与踩坑**。
>
> 建议目录：`playground/concurrent/`，每节一个文件，按顺序手敲运行。

---

## 目录

1. [并发模型总览：Java vs Go](#1-并发模型总览java-vs-go)
2. [goroutine 基础](#2-goroutine-基础)
3. [sync.WaitGroup：等待多个任务](#3-syncwaitgroup等待多个任务)
4. [channel 基础：无缓冲与有缓冲](#4-channel-基础无缓冲与有缓冲)
5. [channel 关闭、range 与单向 channel](#5-channel-关闭range-与单向-channel)
6. [select：多路复用](#6-select多路复用)
7. [sync.Mutex 与 sync.RWMutex](#7-syncmutex-与-syncrwmutex)
8. [sync.Once、sync.Pool 与其他工具](#8-synconcesyncpool-与其他工具)
9. [context：取消、超时与传值](#9-context取消超时与传值)
10. [经典模式：Worker Pool、Pipeline、Fan-out/Fan-in](#10-经典模式worker-poolpipelinefan-outfan-in)
11. [常见陷阱与 race detector](#11-常见陷阱与-race-detector)
12. [与 Java 并发 API 对照表](#12-与-java-并发-api-对照表)
13. [综合练习：并发下载器](#13-综合练习并发下载器)

---

## 1. 并发模型总览：Java vs Go

### 核心思想差异

| 维度 | Java | Go |
|------|------|-----|
| 并发单元 | OS 线程（1MB 栈） | **goroutine**（KB 级栈，M:N 调度） |
| 创建成本 | 较重，通常用线程池 | 很轻，可开成千上万个 |
| 通信方式 | 共享内存 + 锁（`synchronized`、`Lock`） | **「不要通过共享内存通信，而要通过通信共享内存」** |
| 主要工具 | `Thread`、`ExecutorService`、`CompletableFuture`、`BlockingQueue` | `go`、`channel`、`sync`、`context` |
| 哲学 | 多种范式并存 | channel + goroutine 为第一公民 |

Go 的 slogan：**CSP（Communicating Sequential Processes）** — 用 channel 在 goroutine 之间传递数据，减少锁竞争。

### 手敲：感受 goroutine 的轻量

文件 `playground/concurrent/01_overview.go`：

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup

	start := time.Now()
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			time.Sleep(10 * time.Millisecond)
		}(i)
	}
	wg.Wait()
	fmt.Println("1000 goroutines done in", time.Since(start))
}
```

Java 若 `new Thread()` × 1000 也能跑，但内存与调度开销明显更大；Java 通常用线程池：

```java
ExecutorService pool = Executors.newFixedThreadPool(50);
for (int i = 0; i < 1000; i++) {
    pool.submit(() -> Thread.sleep(10));
}
pool.shutdown();
pool.awaitTermination(1, TimeUnit.MINUTES);
```

---

## 2. goroutine 基础

### 语法

```go
go functionCall()      // 启动 goroutine
go func() { ... }()    // 匿名函数
```

- 主 goroutine（`main`）退出 → **整个程序退出**，不管子 goroutine 是否跑完。
- 因此几乎总是需要 **WaitGroup / channel / context** 来协调结束。

### 手敲示例

文件 `playground/concurrent/02_goroutine.go`：

```go
package main

import (
	"fmt"
	"time"
)

func say(msg string) {
	for i := 0; i < 3; i++ {
		fmt.Println(msg, i)
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	go say("async") // 异步执行
	say("sync")     // 主 goroutine 同步执行

	time.Sleep(500 * time.Millisecond) // 临时等待（生产代码不要用 sleep 协调）
	fmt.Println("main exit")
}
```

### ⚠️ 闭包陷阱（Java 转 Go 必考）

**错误写法：**

```go
for i := 0; i < 3; i++ {
    go func() {
        fmt.Println(i) // 很可能三次都打印 3
    }()
}
```

**原因：** 匿名函数捕获的是变量 `i` 的引用，循环结束时 `i == 3`。

**正确写法：传参拷贝**

```go
for i := 0; i < 3; i++ {
    go func(n int) {
        fmt.Println(n)
    }(i)
}
```

Java 在增强 for 循环里也有类似问题（lambda 捕获循环变量），Go 更常见，务必养成传参习惯。

### Java 对比

```java
new Thread(() -> say("async")).start();
// 或
CompletableFuture.runAsync(() -> say("async"));
```

---

## 3. sync.WaitGroup：等待多个任务

### 概念

`WaitGroup` 类似 Java 的 `CountDownLatch`（或 `Phaser` 的简化版）：

- `Add(n)`：增加 n 个待完成任务
- `Done()`：完成 1 个（内部 counter -1）
- `Wait()`：阻塞直到 counter 为 0

### 手敲示例

文件 `playground/concurrent/03_waitgroup.go`：

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("worker %d start\n", id)
	time.Sleep(time.Duration(id*100) * time.Millisecond)
	fmt.Printf("worker %d done\n", id)
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1) // 可以在 go 之前 Add
		go worker(i, &wg)
	}

	wg.Wait()
	fmt.Println("all workers finished")
}
```

### Java 对比

```java
CountDownLatch latch = new CountDownLatch(3);
for (int i = 1; i <= 3; i++) {
    int id = i;
    new Thread(() -> {
        try {
            worker(id);
        } finally {
            latch.countDown();
        }
    }).start();
}
latch.await();
```

**注意：** `WaitGroup` 必须传**指针** `&wg`，因为 `Done()` 会修改内部状态。

---

## 4. channel 基础：无缓冲与有缓冲

### 概念

```go
ch := make(chan int)      // 无缓冲：发送方阻塞直到有人接收
ch := make(chan int, 10)  // 缓冲 10：满则发送阻塞，空则接收阻塞
```

| 类型 | 行为 | Java 近似 |
|------|------|-----------|
| 无缓冲 channel | 同步 handoff，「准备好才交接」 | `SynchronousQueue` |
| 有缓冲 channel | 异步队列，满/空时阻塞 | `ArrayBlockingQueue` |

### 手敲：无缓冲 channel

文件 `playground/concurrent/04_channel_unbuffered.go`：

```go
package main

import "fmt"

func main() {
	ch := make(chan string)

	go func() {
		ch <- "hello" // 发送，直到 main 接收才继续
		fmt.Println("sent")
	}()

	msg := <-ch // 接收，阻塞直到有数据
	fmt.Println("received:", msg)
}
```

### 手敲：有缓冲 channel

文件 `playground/concurrent/05_channel_buffered.go`：

```go
package main

import "fmt"

func main() {
	ch := make(chan int, 2)

	ch <- 1
	ch <- 2
	// ch <- 3  // 会阻塞：缓冲已满

	fmt.Println(<-ch)
	fmt.Println(<-ch)
}
```

### 方向

- `ch <- value`：发送
- `value := <-ch`：接收
- 默认 FIFO

---

## 5. channel 关闭、range 与单向 channel

### 关闭 channel

```go
close(ch)
```

规则：

1. **只有发送方**应该 `close`（接收方 close 是逻辑错误）。
2. 向已关闭的 channel 发送 → **panic**。
3. 从已关闭的 channel 接收 → 立即返回零值，`ok == false`。

```go
v, ok := <-ch
if !ok {
    // channel 已关闭且无数据
}
```

### 手敲：生产者-消费者

文件 `playground/concurrent/06_producer_consumer.go`：

```go
package main

import "fmt"

func producer(out chan<- int) {
	for i := 1; i <= 5; i++ {
		out <- i
	}
	close(out) // 生产完毕，关闭 channel
}

func consumer(in <-chan int) {
	for n := range in { // 自动读到 channel 关闭
		fmt.Println("got", n)
	}
	fmt.Println("consumer done")
}

func main() {
	ch := make(chan int, 3)
	go producer(ch)
	consumer(ch)
}
```

### 单向 channel 类型

```go
chan<- int  // 只发送
<-chan int  // 只接收
```

用于函数签名，**编译期约束**谁可以发送/接收，类似 Java 接口隔离。

### Java 对比

Java 没有内置 channel；通常 `BlockingQueue` + `put/take`，关闭用 `poison pill` 或 `interrupt` 模拟。Go 的 `close` + `range` 更统一。

---

## 6. select：多路复用

### 概念

`select` 同时等待多个 channel 操作，**随机**选一个就绪的执行（类似 Java NIO 的 `Selector`，或 `CompletableFuture.anyOf`）。

### 手敲示例

文件 `playground/concurrent/07_select.go`：

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(200 * time.Millisecond)
		ch1 <- "from ch1"
	}()
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch2 <- "from ch2"
	}()

	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println(msg1)
		case msg2 := <-ch2:
			fmt.Println(msg2)
		}
	}
}
```

### 超时（非常常用）

```go
select {
case v := <-ch:
    fmt.Println(v)
case <-time.After(3 * time.Second):
    fmt.Println("timeout")
}
```

类似 Java：

```java
future.get(3, TimeUnit.SECONDS);
```

### 非阻塞 default

```go
select {
case v := <-ch:
    fmt.Println(v)
default:
    fmt.Println("no data ready")
}
```

---

## 7. sync.Mutex 与 sync.RWMutex

### 何时用锁？

Go 鼓励 channel，但**共享可变状态**仍需要锁（类似 Java `synchronized` / `ReentrantLock`）。

### 手敲：Mutex

文件 `playground/concurrent/08_mutex.go`：

```go
package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	mu    sync.Mutex
	value int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

func main() {
	var c Counter
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Inc()
		}()
	}
	wg.Wait()
	fmt.Println(c.Value()) // 1000
}
```

### RWMutex：读多写少

```go
var mu sync.RWMutex

mu.RLock()   // 多个读者可同时持有
// 读操作
mu.RUnlock()

mu.Lock()    // 写者独占
// 写操作
mu.Unlock()
```

类似 Java `ReentrantReadWriteLock`。

### channel vs mutex 怎么选？

| 场景 | 推荐 |
|------|------|
| 传递所有权、任务队列、流水线 | channel |
| 保护 struct 内部几个字段的一致性 | mutex |
| 缓存、计数器、map | mutex 或 `sync/atomic` |

---

## 8. sync.Once、sync.Pool 与其他工具

### sync.Once — 单例初始化

类似 Java 枚举单例或 `synchronized` 懒加载：

```go
var once sync.Once
var instance *Database

func GetDB() *Database {
    once.Do(func() {
        instance = &Database{ /* 连接 */ }
    })
    return instance
}
```

### sync.Pool — 临时对象池

减少 GC 压力，存**可复用**临时对象（如 `bytes.Buffer`），类似 Java 的 `ObjectPool`（Apache Commons Pool 思路，但更轻）。

```go
var pool = sync.Pool{
    New: func() any { return new(bytes.Buffer) },
}

buf := pool.Get().(*bytes.Buffer)
buf.Reset()
defer pool.Put(buf)
```

### sync/atomic — 简单计数

无锁整数操作，适合统计计数（复杂状态仍用 mutex）：

```go
var count atomic.Int64
count.Add(1)
count.Load()
```

Java 对应 `AtomicInteger`、`LongAdder`。

### sync.Map — 并发 map

Go 内置 map **不是**并发安全的。多 goroutine 读写普通 map 会 **fatal error**。

选项：

1. `map + sync.RWMutex`（最常用，可控）
2. `sync.Map`（读多写少、key 相对固定的特殊场景）

---

## 9. context：取消、超时与传值

### 概念

`context` 包（Go 1.7+）是并发与 **HTTP/微服务** 的标配，用于：

- **取消**子 goroutine 树
- **超时/截止时间**
- **传递请求级 metadata**（trace id 等）

类似 Java 的 `CancellationToken` + 超时链，但已是语言生态标准。

### 手敲：超时取消

文件 `playground/concurrent/09_context.go`：

```go
package main

import (
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context, name string) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println(name, "cancelled:", ctx.Err())
			return
		default:
			fmt.Println(name, "working...")
			time.Sleep(300 * time.Millisecond)
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	go worker(ctx, "A")
	go worker(ctx, "B")

	time.Sleep(2 * time.Second)
	fmt.Println("main exit")
}
```

### 常用 API

| 函数 | 作用 |
|------|------|
| `context.Background()` | 根 context |
| `context.WithCancel(parent)` | 手动 cancel |
| `context.WithTimeout(parent, d)` | 超时自动 cancel |
| `context.WithDeadline(parent, t)` | 截止时间 |
| `context.WithValue(parent, k, v)` | 传值（少滥用） |

### 规则

1. **第一个参数**惯例传 `ctx context.Context`。
2. `cancel()` 务必 `defer cancel()`，避免泄漏。
3. 不要把 `context.WithValue` 当通用 DI 容器。

---

## 10. 经典模式：Worker Pool、Pipeline、Fan-out/Fan-in

### 10.1 Worker Pool（固定并发度）

Java：`ThreadPoolExecutor` + 任务队列。

Go：N 个 worker goroutine + job channel + result channel。

文件 `playground/concurrent/10_worker_pool.go`：

```go
package main

import (
	"fmt"
	"sync"
)

func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range jobs {
		results <- j * 2
		fmt.Printf("worker %d processed job %d\n", id, j)
	}
}

func main() {
	const numWorkers = 3
	jobs := make(chan int, 10)
	results := make(chan int, 10)

	var wg sync.WaitGroup
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}

	go func() {
		for j := 1; j <= 9; j++ {
			jobs <- j
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		fmt.Println("result:", r)
	}
}
```

### 10.2 Pipeline（流水线）

Stage1 → channel → Stage2 → channel → Stage3

```go
func gen(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        for _, n := range nums {
            out <- n
        }
        close(out)
    }()
    return out
}

func sq(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in {
            out <- n * n
        }
        close(out)
    }()
    return out
}

// main: for n := range sq(gen(1,2,3,4)) { ... }
```

类似 Java Stream 的 `map` 链，但是**并发**、**懒执行**、基于 channel。

### 10.3 Fan-out / Fan-in

- **Fan-out**：一个 producer，多个 worker 并行消费
- **Fan-in**：多个 channel 合并到一个（常用 `select` 或额外 goroutine）

---

## 11. 常见陷阱与 race detector

### 陷阱清单

| 陷阱 | 说明 |
|------|------|
| main 提前退出 | 子 goroutine 还没跑完程序就结束 |
| 闭包捕获循环变量 | 见第 2 节，传参解决 |
| 向 nil channel 发送/接收 | **永久阻塞** |
| 向已关闭 channel 发送 | panic |
| 多个 goroutine 无保护写 map | 运行时 fatal error |
| 用 sleep 协调 | 仅 demo 可用，生产用 WaitGroup/context |
| 忘记 close 导致 range 死锁 | producer 负责 close |
| 锁顺序不一致 | 死锁（和 Java 一样） |

### race detector（竞态检测）

开发/测试时开启：

```bash
go run -race playground/concurrent/08_mutex.go
```

去掉 mutex 再跑，会报告 data race。类似 Java 没有内置等价物，主要靠 Code Review + TSAN 类工具。

---

## 12. 与 Java 并发 API 对照表

| 需求 | Java | Go |
|------|------|-----|
| 启动异步任务 | `new Thread` / `runAsync` | `go func()` |
| 线程池 | `ExecutorService` | Worker Pool + channel |
| 等待多个任务 | `CountDownLatch` / `join` | `sync.WaitGroup` |
| 阻塞队列 | `BlockingQueue` | buffered channel |
| 锁 | `synchronized` / `Lock` | `sync.Mutex` |
| 读写锁 | `ReadWriteLock` | `sync.RWMutex` |
| 原子变量 | `AtomicInteger` | `sync/atomic` |
| 异步结果组合 | `CompletableFuture` | channel + goroutine / errgroup |
| 超时取消 | `Future.get(timeout)` | `context.WithTimeout` + select |
| 并行 Stream | `parallelStream()` | goroutine + channel（无直接等价） |
| 线程本地 | `ThreadLocal` | 通常用参数传递，或 `context.WithValue` |

### errgroup（补充）

第三方常用：`golang.org/x/sync/errgroup` — 一组 goroutine 中任一 error 则全部 cancel，类似 `CompletableFuture.allOf` + 异常传播。标准库学熟后再引入。

---

## 13. 综合练习：并发下载器

### 需求

模拟并发「下载」多个 URL（用 sleep 代替真实 HTTP），限制最大并发数为 3，汇总结果。

文件 `playground/concurrent/13_download.go`：

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func download(id int) string {
	time.Sleep(time.Duration(id*100) * time.Millisecond)
	return fmt.Sprintf("content-%d", id)
}

func main() {
	ids := []int{1, 2, 3, 4, 5, 6, 7, 8}
	const maxConcurrent = 3

	sem := make(chan struct{}, maxConcurrent) // 信号量
	results := make([]string, len(ids))
	var wg sync.WaitGroup

	for i, id := range ids {
		wg.Add(1)
		go func(index, jobID int) {
			defer wg.Done()
			sem <- struct{}{}        // 获取令牌
			defer func() { <-sem }() // 释放令牌

			results[index] = download(jobID)
		}(i, id)
	}

	wg.Wait()
	for _, r := range results {
		fmt.Println(r)
	}
}
```

### 信号量模式

`chan struct{}` 作 counting semaphore，类似 Java `Semaphore(3)`：

```java
Semaphore sem = new Semaphore(3);
sem.acquire();
try { download(id); } finally { sem.release(); }
```

---

## 学习路线建议

| 顺序 | 文件 | 掌握点 |
|------|------|--------|
| 1 | 02_goroutine.go | go 关键字、闭包陷阱 |
| 2 | 03_waitgroup.go | 等待完成 |
| 3 | 04–05 channel | 无缓冲/有缓冲 |
| 4 | 06 producer_consumer | close + range |
| 5 | 07 select | 超时、多路复用 |
| 6 | 08 mutex | 共享状态保护 |
| 7 | 09 context | 取消与超时 |
| 8 | 10 worker_pool | 固定并发 |
| 9 | 13 download | 信号量综合 |

---

## 延伸阅读

- [Go 官方 Blog：Share Memory By Communicating](https://go.dev/blog/c-share-memory-by-communicating)
- [Go 官方 Blog：Pipelines and cancellation](https://go.dev/blog/pipelines)
- [Effective Go - Concurrency](https://go.dev/doc/effective_go#concurrency)
- 命令：`go doc sync.Mutex`、`go doc context`

下一篇：[Go Web入门教程-从Java转Go.md](./Go%20Web入门教程-从Java转Go.md)
