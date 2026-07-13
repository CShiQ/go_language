// 第 13 章：测试与性能 —— 测试代码演示
//
// 测试文件命名规则：xxx_test.go；测试函数以 Test/Benchmark/Example 开头。
//
// 常用运行命令（在本目录下执行）：
//
//	go test -v                 // 运行全部单元测试，详细输出
//	go test -run TestAdd       // 只运行名称匹配 TestAdd 的测试
//	go test -bench=.           // 运行全部基准测试
//	go test -bench=. -benchmem // 基准测试并显示内存分配
//	go test -cover             // 显示测试覆盖率
//	go test -race              // 竞态检测
package mathutil

import (
	"fmt"
	"testing"
)

// ==================== 13.1 单元测试 ====================

// TestAdd 是一个基本的单元测试，函数签名固定为 func(t *testing.T)
func TestAdd(t *testing.T) {
	result := Add(2, 3)
	expected := 5
	if result != expected {
		// t.Errorf 记录错误但继续执行
		t.Errorf("Add(2,3) = %d; 期望 %d", result, expected)
	}
}

// ==================== 13.2 表驱动测试（推荐）====================

// TestAddTableDriven 一次覆盖多组用例，是 Go 社区最惯用的测试模式
func TestAddTableDriven(t *testing.T) {
	// 定义测试用例表
	tests := []struct {
		name     string // 用例名称
		a, b     int    // 输入
		expected int    // 期望输出
	}{
		{"正数", 2, 3, 5},
		{"负数", -1, -1, -2},
		{"零", 0, 0, 0},
		{"正负", 5, -3, 2},
	}

	for _, tt := range tests {
		// t.Run 为每个用例创建子测试，失败时能精确定位到用例名
		t.Run(tt.name, func(t *testing.T) {
			if got := Add(tt.a, tt.b); got != tt.expected {
				t.Errorf("Add(%d,%d) = %d; 期望 %d", tt.a, tt.b, got, tt.expected)
			}
		})
	}
}

// TestFib 测试斐波那契
func TestFib(t *testing.T) {
	cases := map[int]int{0: 0, 1: 1, 2: 1, 5: 5, 10: 55}
	for n, want := range cases {
		if got := Fib(n); got != want {
			t.Errorf("Fib(%d) = %d; 期望 %d", n, got, want)
		}
	}
}

// ==================== 13.4 基准测试 ====================

// BenchmarkAdd 基准测试，签名为 func(b *testing.B)。b.N 由框架自动调整
func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Add(2, 3)
	}
}

// BenchmarkFib 对较慢的递归斐波那契做基准测试
func BenchmarkFib(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Fib(10)
	}
}

// ==================== 13.5 示例测试 ====================

// ExampleAdd 示例测试：注释中 Output: 后的内容会被自动校验，
// 同时该示例会显示在包的文档中，一举两得。
func ExampleAdd() {
	fmt.Println(Add(1, 2))
	// Output: 3
}
