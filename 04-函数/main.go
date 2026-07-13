// 第 4 章：函数 —— 代码演示
//
// 运行方式：go run main.go
//
// 本文件演示：函数定义、多返回值、命名返回值、可变参数、
// 函数作为值/参数、匿名函数与闭包、递归、panic/recover。
package main

import (
	"errors"
	"fmt"
)

// ==================== 4.1 函数定义 ====================

// add 相同类型的参数可以合并写：a, b int
func add(a, b int) int {
	return a + b
}

// ==================== 4.2 多返回值 ====================

// divide 返回商和错误。Go 惯用「结果 + error」双返回值处理异常
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("除数不能为零")
	}
	return a / b, nil
}

// ==================== 4.3 命名返回值 ====================

// split 命名返回值 x、y 在函数开始时已声明，可直接使用，return 后自动返回
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return // 裸返回，等价于 return x, y
}

// ==================== 4.4 可变参数 ====================

// sum 接收任意个 int 参数，nums 在函数内是一个 []int 切片
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// ==================== 4.5 函数作为参数 ====================

// apply 接收一个「func(int, int) int」类型的函数作为参数
func apply(f func(int, int) int, a, b int) int {
	return f(a, b)
}

// ==================== 4.6 闭包 ====================

// counter 返回一个闭包函数，该函数捕获并持有外部的 count 变量
func counter() func() int {
	count := 0
	return func() int {
		count++ // 每次调用都会修改被捕获的 count
		return count
	}
}

// ==================== 4.7 递归 ====================

// factorial 计算 n 的阶乘：n! = n * (n-1)!
func factorial(n int) int {
	if n <= 1 { // 递归终止条件
		return 1
	}
	return n * factorial(n-1)
}

// ==================== 4.8 panic 与 recover ====================

// safeDivide 用 defer + recover 捕获除零 panic，避免程序崩溃
func safeDivide(a, b int) (result int) {
	defer func() {
		if r := recover(); r != nil { // recover 捕获 panic
			fmt.Println("  已恢复，捕获到 panic:", r)
			result = 0 // 修改命名返回值
		}
	}()
	return a / b // 当 b=0 时触发 panic
}

func main() {
	// 4.1 基本调用
	fmt.Println("===== 4.1 函数定义 =====")
	fmt.Println("add(3, 4) =", add(3, 4))

	// 4.2 多返回值
	fmt.Println("\n===== 4.2 多返回值 =====")
	if result, err := divide(10, 2); err == nil {
		fmt.Println("10 / 2 =", result)
	}
	if _, err := divide(10, 0); err != nil {
		fmt.Println("10 / 0 出错:", err)
	}

	// 4.3 命名返回值
	fmt.Println("\n===== 4.3 命名返回值 =====")
	x, y := split(17)
	fmt.Printf("split(17) = %d, %d\n", x, y)

	// 4.4 可变参数
	fmt.Println("\n===== 4.4 可变参数 =====")
	fmt.Println("sum(1,2,3) =", sum(1, 2, 3))
	numbers := []int{10, 20, 30, 40}
	fmt.Println("sum(切片展开...) =", sum(numbers...)) // 用 ... 把切片展开传入

	// 4.5 函数作为值与参数
	fmt.Println("\n===== 4.5 函数作为值/参数 =====")
	multiply := func(a, b int) int { return a * b } // 匿名函数赋值给变量
	fmt.Println("apply(multiply, 3, 4) =", apply(multiply, 3, 4))
	fmt.Println("apply(add, 3, 4) =", apply(add, 3, 4))

	// 4.6 匿名函数与闭包
	fmt.Println("\n===== 4.6 匿名函数与闭包 =====")
	func() { // 定义并立即执行匿名函数
		fmt.Println("  这是一个立即执行的匿名函数")
	}()
	c := counter() // 得到一个计数器闭包
	fmt.Printf("闭包计数: %d %d %d\n", c(), c(), c())

	// 4.7 递归
	fmt.Println("\n===== 4.7 递归 =====")
	fmt.Println("factorial(5) =", factorial(5)) // 120

	// 4.8 panic/recover
	fmt.Println("\n===== 4.8 panic / recover =====")
	fmt.Println("safeDivide(10, 2) =", safeDivide(10, 2))
	fmt.Println("safeDivide(10, 0) 触发 panic：")
	fmt.Println("safeDivide(10, 0) =", safeDivide(10, 0)) // 被 recover 捕获，返回 0
	fmt.Println("程序继续正常运行，没有崩溃")
}
