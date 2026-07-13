# 第 9 章 并发编程

并发是 Go 的杀手级特性。通过 goroutine 和 channel，Go 让并发编程变得简单。

## 9.1 goroutine

goroutine 是轻量级线程，由 Go 运行时调度，开销极小（初始仅 2KB 栈）：

```go
func say(s string) {
    for i := 0; i < 3; i++ {
        fmt.Println(s)
        time.Sleep(100 * time.Millisecond)
    }
}

func main() {
    go say("world")  // 启动一个 goroutine
    say("hello")     // 主 goroutine 继续执行
}
```

> ⚠️ main 函数结束时，所有 goroutine 都会被终止。

## 9.2 channel 通道

channel 是 goroutine 之间通信的管道，遵循「通过通信共享内存」的理念：

```go
ch := make(chan int)       // 无缓冲通道
ch := make(chan int, 5)    // 有缓冲通道，容量5

ch <- 42                   // 发送
value := <-ch              // 接收

close(ch)                  // 关闭通道
```

### 无缓冲 vs 有缓冲

- **无缓冲**：发送和接收必须同时就绪（同步）
- **有缓冲**：缓冲未满可发送，未空可接收（异步）

## 9.3 channel 实战

```go
func worker(ch chan int) {
    result := 0
    for i := 1; i <= 100; i++ {
        result += i
    }
    ch <- result  // 把结果发送回主 goroutine
}

func main() {
    ch := make(chan int)
    go worker(ch)
    fmt.Println(<-ch)  // 接收结果，阻塞直到有值
}
```

## 9.4 range 遍历 channel

```go
func producer(ch chan int) {
    for i := 0; i < 5; i++ {
        ch <- i
    }
    close(ch)  // 必须关闭，否则 range 死锁
}

func main() {
    ch := make(chan int)
    go producer(ch)
    for v := range ch {  // 持续接收直到通道关闭
        fmt.Println(v)
    }
}
```

## 9.5 select 多路复用

```go
select {
case msg1 := <-ch1:
    fmt.Println("来自 ch1:", msg1)
case msg2 := <-ch2:
    fmt.Println("来自 ch2:", msg2)
case <-time.After(1 * time.Second):
    fmt.Println("超时")
default:
    fmt.Println("无数据（非阻塞）")
}
```

## 9.6 sync 包

### WaitGroup：等待一组 goroutine 完成

```go
var wg sync.WaitGroup

for i := 0; i < 5; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        fmt.Println("worker", id)
    }(i)
}
wg.Wait()  // 阻塞直到所有 Done
```

### Mutex：互斥锁

```go
type Counter struct {
    mu    sync.Mutex
    count int
}

func (c *Counter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.count++
}
```

### Once：只执行一次

```go
var once sync.Once
once.Do(func() {
    fmt.Println("只执行一次，用于单例初始化")
})
```

## 9.7 context 上下文

用于控制 goroutine 的生命周期、超时与取消：

```go
import "context"

// 超时控制
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

select {
case <-ctx.Done():
    fmt.Println("超时或取消:", ctx.Err())
case result := <-doWork():
    fmt.Println(result)
}
```

## 9.8 常见并发模式

### Worker Pool（工作池）

```go
func worker(id int, jobs <-chan int, results chan<- int) {
    for j := range jobs {
        results <- j * 2
    }
}

func main() {
    jobs := make(chan int, 100)
    results := make(chan int, 100)

    for w := 1; w <= 3; w++ {
        go worker(w, jobs, results)
    }

    for j := 1; j <= 9; j++ {
        jobs <- j
    }
    close(jobs)

    for a := 1; a <= 9; a++ {
        <-results
    }
}
```

## 9.9 并发陷阱

- **数据竞争**：多个 goroutine 同时读写共享变量，用 `go run -race` 检测
- **死锁**：所有 goroutine 都在等待，程序卡死
- **goroutine 泄漏**：goroutine 永远阻塞无法退出
- **循环变量捕获**：Go 1.22 前需显式传参（如上面 `func(id int)`）

## 本章小结

掌握了 goroutine、channel、select、sync 与 context，这是 Go 并发的核心。下一章学习包与模块管理。

⬅️ 上一章：[08 - 错误处理](../08-错误处理/README.md)
➡️ 下一章：[10 - 包与模块](../10-包与模块/README.md)
