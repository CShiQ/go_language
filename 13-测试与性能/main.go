// 第 13 章：测试与性能 —— 主程序演示
//
// 本目录是一个完整模块，结构如下：
//
//	13-测试与性能/
//	├── go.mod
//	├── main.go                    // 本文件，演示调用被测代码
//	└── mathutil/
//	    ├── mathutil.go            // 被测业务代码
//	    └── mathutil_test.go       // 单元/表驱动/基准/示例测试
//
// 运行主程序：      go run .
// 运行测试：        go test ./...            （递归运行所有子包测试）
// 详细测试：        go test -v ./mathutil
// 基准测试：        go test -bench=. -benchmem ./mathutil
// 覆盖率：          go test -cover ./mathutil
package main

import (
	"fmt"

	"ch13demo/mathutil"
)

func main() {
	fmt.Println("===== 调用被测代码 mathutil =====")
	fmt.Println("Add(2, 3) =", mathutil.Add(2, 3))
	fmt.Println("Fib(10)   =", mathutil.Fib(10))

	fmt.Println("\n本章要点：")
	fmt.Println("- 测试文件名必须以 _test.go 结尾")
	fmt.Println("- 单元测试函数名以 Test 开头，参数为 *testing.T")
	fmt.Println("- 基准测试函数名以 Benchmark 开头，参数为 *testing.B")
	fmt.Println("- 示例测试函数名以 Example 开头，用 // Output: 校验输出")
	fmt.Println("\n请运行以下命令查看测试效果：")
	fmt.Println("  go test -v ./mathutil")
	fmt.Println("  go test -bench=. -benchmem ./mathutil")
	fmt.Println("  go test -cover ./mathutil")
}
