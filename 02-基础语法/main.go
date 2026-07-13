// 第 2 章：基础语法 —— 代码演示
//
// 运行方式：go run main.go
//
// 本文件演示：变量声明、常量与 iota、基本数据类型与零值、
// 字符串处理、类型转换、运算符、格式化输出。
package main

import (
	"fmt"
	"strconv" // 字符串与数字互转
	"strings" // 字符串处理，如 Builder
)

// ==================== 2.2 常量与 iota ====================

// 普通常量
const Pi = 3.14159

// iota 枚举：在 const 块中从 0 开始，每行自增 1
const (
	Sunday    = iota // 0
	Monday           // 1
	Tuesday          // 2
	Wednesday        // 3
)

func main() {
	// ==================== 2.1 变量声明 ====================
	fmt.Println("===== 2.1 变量声明 =====")

	// 标准声明：var 变量名 类型 = 值
	var name string = "Go"
	var age int = 15

	// 类型推断：省略类型，由右值自动推断
	var lang = "Golang" // 推断为 string

	// 短变量声明（只能在函数内使用）
	version := 1.21 // 推断为 float64

	// 批量声明
	var (
		city string = "Beijing"
		ok   bool   = true
	)

	fmt.Println(name, age, lang, version, city, ok)

	// ==================== 2.2 常量 ====================
	fmt.Println("\n===== 2.2 常量与 iota =====")
	fmt.Println("Pi =", Pi)
	fmt.Println("星期枚举:", Sunday, Monday, Tuesday, Wednesday) // 0 1 2 3

	// ==================== 2.3 基本数据类型与零值 ====================
	fmt.Println("\n===== 2.3 基本类型与零值 =====")
	var (
		i int     // 零值 0
		f float64 // 零值 0
		b bool    // 零值 false
		s string  // 零值 ""（空字符串）
	)
	// %q 会给字符串加引号，便于看到空字符串
	fmt.Printf("int 零值=%d, float64 零值=%g, bool 零值=%t, string 零值=%q\n", i, f, b, s)

	// byte 是 uint8 的别名，rune 是 int32 的别名（代表一个 Unicode 码点）
	var by byte = 'A' // 字符 A 的 ASCII 码 65
	var ru rune = '中' // 中文字符的 Unicode 码点
	fmt.Printf("byte 'A'=%d, rune '中'=%d\n", by, ru)

	// ==================== 2.4 字符串 ====================
	fmt.Println("\n===== 2.4 字符串 =====")
	str := "Hello, 世界"
	fmt.Println("字节长度 len =", len(str))         // 中文占 3 字节，结果是 13
	fmt.Println("字符个数(rune) =", len([]rune(str))) // 按字符数是 9

	// 按 rune（字符）遍历字符串，i 是字节索引，c 是字符
	fmt.Print("逐字符遍历: ")
	for i, c := range str {
		fmt.Printf("[%d:%c] ", i, c)
	}
	fmt.Println()

	// 字符串拼接：少量用 +
	greeting := "Hello" + ", " + "Go"
	fmt.Println("拼接:", greeting)

	// 大量拼接推荐用 strings.Builder（高效，避免频繁分配内存）
	var sb strings.Builder
	for i := 0; i < 3; i++ {
		sb.WriteString("Go! ")
	}
	fmt.Println("Builder 拼接:", sb.String())

	// ==================== 2.5 类型转换 ====================
	fmt.Println("\n===== 2.5 类型转换 =====")
	// Go 不支持隐式转换，必须显式转换
	var n int = 100
	var fl float64 = float64(n) // int -> float64
	var u uint = uint(fl)       // float64 -> uint
	fmt.Printf("int=%d -> float64=%.1f -> uint=%d\n", n, fl, u)

	// 字符串与数字互转用 strconv
	num, _ := strconv.Atoi("123") // string -> int（第二个返回值是 error，这里忽略）
	text := strconv.Itoa(456)     // int -> string
	fmt.Printf("Atoi(\"123\")=%d, Itoa(456)=%q\n", num, text)

	// ==================== 2.6 运算符 ====================
	fmt.Println("\n===== 2.6 运算符 =====")
	a, c := 7, 3
	fmt.Printf("算术: %d+%d=%d, %d-%d=%d, %d*%d=%d, %d/%d=%d, %d%%%d=%d\n",
		a, c, a+c, a, c, a-c, a, c, a*c, a, c, a/c, a, c, a%c)
	fmt.Printf("关系: %d>%d 是 %t\n", a, c, a > c)
	fmt.Printf("逻辑: true && false = %t, true || false = %t, !true = %t\n",
		true && false, true || false, !true)
	fmt.Printf("位运算: 6&3=%d, 6|3=%d, 6^3=%d, 1<<4=%d\n", 6&3, 6|3, 6^3, 1<<4)

	// ==================== 2.7 格式化输出 ====================
	fmt.Println("\n===== 2.7 格式化输出 =====")
	fmt.Printf("%%d 整数: %d\n", 42)
	fmt.Printf("%%s 字符串: %s\n", "hi")
	fmt.Printf("%%f 浮点: %f\n", 3.14)
	fmt.Printf("%%.2f 保留2位: %.2f\n", 3.14159)
	fmt.Printf("%%v 默认格式: %v\n", []int{1, 2, 3})
	fmt.Printf("%%T 类型: %T\n", 3.14)
	fmt.Printf("%%t 布尔: %t\n", true)
}
