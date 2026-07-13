// 第 9 章：并发编程 —— 代码演示
//
// 运行方式：go run main.go
// 检测数据竞争：  go run -race main.go
//
// 本文件演示：goroutine、channel（无缓冲/有缓冲）、range 遍历 channel、
// select 多路复用、sync（WaitGroup / Mutex / Once）、context 超时、Worker Pool。
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// worker 计算 1..100 之和，把结果通过 channel 发回
func worker(ch chan int) {
	result := 0
	for i := 1; i <= 100; i++ {
		result += i
	}
	ch <- result // 发送结果
}

// producer 向 channel 发送 0..4，然后关闭
func producer(ch chan int) {
	for i := 0; i < 5; i++ {
		ch <- i
	}
	close(ch) // 必须关闭，否则接收方的 range 会死锁
}

// Counter 用互斥锁保护共享计数器，避免数据竞争
type Counter struct {
	mu    sync.Mutex
	count int
}

func (c *Counter) Inc() {
	c.mu.Lock()         // 加锁
	defer c.mu.Unlock() // 函数返回时解锁
	c.count++
}

// poolWorker 工作池中的工作者：从 jobs 取任务，把结果写入 results
func poolWorker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs { // <-chan 只读，chan<- 只写
		results <- j * 2 // 模拟处理：翻倍
	}
}

func main() {
	// ==================== 9.1 goroutine ====================
	fmt.Println("===== 9.1 goroutine =====")
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { // go 关键字启动一个 goroutine（轻量级线程）
		defer wg.Done()
		fmt.Println("  来自 goroutine 的问候")
	}()
	wg.Wait() // 等待该 goroutine 结束（否则 main 可能先退出）

	// ==================== 9.3 channel 实战 ====================
	fmt.Println("\n===== 9.3 channel 传递结果 =====")
	ch := make(chan int) // 无缓冲 channel
	go worker(ch)
	fmt.Println("  1..100 之和 =", <-ch) // 接收，阻塞直到有值

	// ==================== 9.4 range 遍历 channel ====================
	fmt.Println("\n===== 9.4 range 遍历 channel =====")
	dataCh := make(chan int)
	go producer(dataCh)
	fmt.Print("  接收到: ")
	for v := range dataCh { // 持续接收，直到 channel 关闭
		fmt.Print(v, " ")
	}
	fmt.Println()

	// ==================== 9.5 select 多路复用 ====================
	fmt.Println("\n===== 9.5 select 多路复用 =====")
	ch1 := make(chan string)
	ch2 := make(chan string)
	go func() { time.Sleep(50 * time.Millisecond); ch1 <- "来自 ch1" }()
	go func() { time.Sleep(100 * time.Millisecond); ch2 <- "来自 ch2" }()
	for i := 0; i < 2; i++ {
		select { // 哪个 case 先就绪就执行哪个
		case msg1 := <-ch1:
			fmt.Println("  ", msg1)
		case msg2 := <-ch2:
			fmt.Println("  ", msg2)
		case <-time.After(1 * time.Second): // 超时保护
			fmt.Println("  超时")
		}
	}

	// ==================== 9.6 sync.WaitGroup ====================
	fmt.Println("\n===== 9.6 WaitGroup 等待一组 goroutine =====")
	var wg2 sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg2.Add(1)          // 计数 +1
		go func(id int) {   // Go 1.22 前循环变量需显式传参，避免捕获问题
			defer wg2.Done() // 完成时计数 -1
			fmt.Printf("  worker %d 完成\n", id)
		}(i)
	}
	wg2.Wait() // 阻塞直到计数归零

	// ==================== 9.6 sync.Mutex ====================
	fmt.Println("\n===== 9.6 Mutex 互斥锁 =====")
	counter := &Counter{}
	var wg3 sync.WaitGroup
	for i := 0; i < 1000; i++ { // 1000 个 goroutine 并发自增
		wg3.Add(1)
		go func() {
			defer wg3.Done()
			counter.Inc()
		}()
	}
	wg3.Wait()
	fmt.Println("  1000 次并发自增结果 =", counter.count, "（有锁保护，结果正确）")

	// ==================== 9.6 sync.Once ====================
	fmt.Println("\n===== 9.6 Once 只执行一次 =====")
	var once sync.Once
	for i := 0; i < 3; i++ {
		once.Do(func() { fmt.Println("  初始化只执行一次（用于单例）") })
	}

	// ==================== 9.7 context 超时控制 ====================
	fmt.Println("\n===== 9.7 context 超时 =====")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel() // 释放 context 资源
	done := make(chan string)
	go func() {
		time.Sleep(200 * time.Millisecond) // 模拟耗时操作（超过超时时间）
		done <- "任务完成"
	}()
	select {
	case <-ctx.Done(): // 超时或被取消
		fmt.Println("  操作被取消:", ctx.Err())
	case result := <-done:
		fmt.Println("  ", result)
	}

	// ==================== 9.8 Worker Pool ====================
	fmt.Println("\n===== 9.8 Worker Pool 工作池 =====")
	jobs := make(chan int, 9)
	results := make(chan int, 9)
	for w := 1; w <= 3; w++ { // 启动 3 个工作者
		go poolWorker(w, jobs, results)
	}
	for j := 1; j <= 9; j++ { // 投递 9 个任务
		jobs <- j
	}
	close(jobs)
	total := 0
	for a := 1; a <= 9; a++ { // 收集 9 个结果
		total += <-results
	}
	fmt.Println("  9 个任务翻倍后求和 =", total) // (1+..+9)*2 = 90
}
