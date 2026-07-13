// mathutil 包：被测代码。
//
// 本章重点是「测试」，因此把可复用的业务逻辑单独放在这个包里，
// 由同目录的 mathutil_test.go 进行单元测试、基准测试与示例测试。
package mathutil

// Add 返回两数之和
func Add(a, b int) int {
	return a + b
}

// Fib 计算斐波那契数列第 n 项（递归实现，故意写得较慢，便于基准测试观察）
func Fib(n int) int {
	if n < 2 {
		return n
	}
	return Fib(n-1) + Fib(n-2)
}
