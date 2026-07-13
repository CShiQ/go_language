// 第 1 章：环境搭建与入门 —— 代码演示
//
// 运行方式（在本文件所在目录下执行）：
//
//	go run main.go        // 直接编译并运行
//	go build -o hello     // 编译成可执行文件 hello(.exe)
//	./hello               // 运行编译产物
//
// package main 声明这是一个「可执行程序」的入口包。
// 只有包名为 main 且含有 main 函数的包，才能被编译成可执行文件。
package main

// import 导入标准库包。
// fmt      —— 格式化输入输出（打印、拼接字符串等）
// runtime  —— 运行时信息（Go 版本、操作系统、CPU 架构等）
import (
	"fmt"
	"runtime"
)

// main 是程序的执行起点。程序从这里开始，到这里结束。
func main() {
	// fmt.Println：打印内容并自动换行。
	fmt.Println("Hello, Go!") // 经典的第一个程序

	// 1. 演示变量与格式化打印
	name := "Golang" // := 是短变量声明，自动推断类型为 string
	year := 2009     // 自动推断为 int
	// Printf 使用占位符格式化输出：%s 表示字符串，%d 表示整数，\n 表示换行
	fmt.Printf("语言名称：%s，诞生年份：%d\n", name, year)

	// 2. 打印当前 Go 运行环境信息（验证环境搭建是否成功）
	fmt.Printf("Go 版本：%s\n", runtime.Version())      // 例如 go1.21.5
	fmt.Printf("操作系统：%s\n", runtime.GOOS)            // 例如 windows / linux / darwin
	fmt.Printf("CPU 架构：%s\n", runtime.GOARCH)         // 例如 amd64 / arm64
	fmt.Printf("逻辑 CPU 核心数：%d\n", runtime.NumCPU()) // 当前机器可用核心数

	// 3. 说明代码结构
	// - package main：主包
	// - import：导入依赖
	// - func main()：入口函数
	// - fmt.Println / Printf：输出
	fmt.Println("环境搭建成功，可以开始学习 Go 了！")
}
