# 第 13 章 测试与性能

Go 内置了强大的测试框架，无需第三方库即可编写单元测试、基准测试。

## 13.1 单元测试

测试文件命名规则：`xxx_test.go`，测试函数以 `Test` 开头。

被测代码 `math.go`：

```go
package mathutil

func Add(a, b int) int {
    return a + b
}
```

测试代码 `math_test.go`：

```go
package mathutil

import "testing"

func TestAdd(t *testing.T) {
    result := Add(2, 3)
    expected := 5
    if result != expected {
        t.Errorf("Add(2,3) = %d; 期望 %d", result, expected)
    }
}
```

运行测试：

```bash
go test                 # 运行当前包测试
go test -v              # 详细输出
go test ./...           # 递归运行所有测试
go test -run TestAdd    # 运行指定测试
```

## 13.2 表驱动测试（推荐）

Go 社区惯用的测试模式，一次覆盖多组用例：

```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"正数", 2, 3, 5},
        {"负数", -1, -1, -2},
        {"零", 0, 0, 0},
        {"正负", 5, -3, 2},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            if got := Add(tt.a, tt.b); got != tt.expected {
                t.Errorf("Add(%d,%d) = %d; 期望 %d",
                    tt.a, tt.b, got, tt.expected)
            }
        })
    }
}
```

## 13.3 测试辅助方法

```go
t.Error(...)    // 记录错误，继续执行
t.Errorf(...)   // 格式化错误
t.Fatal(...)    // 记录错误并立即停止该测试
t.Fatalf(...)   // 格式化并停止
t.Log(...)      // 日志（-v 时显示）
t.Skip(...)     // 跳过测试
t.Helper()      // 标记为辅助函数，错误定位到调用处
```

## 13.4 基准测试（Benchmark）

以 `Benchmark` 开头，参数为 `*testing.B`：

```go
func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {   // b.N 由框架自动调整
        Add(2, 3)
    }
}
```

运行基准测试：

```bash
go test -bench=.                 # 运行所有基准测试
go test -bench=Add               # 运行指定
go test -bench=. -benchmem       # 显示内存分配
```

输出示例：

```
BenchmarkAdd-8   1000000000   0.25 ns/op   0 B/op   0 allocs/op
```

## 13.5 示例测试（Example）

以 `Example` 开头，注释中的 `Output:` 会被校验，同时作为文档：

```go
func ExampleAdd() {
    fmt.Println(Add(1, 2))
    // Output: 3
}
```

## 13.6 测试覆盖率

```bash
go test -cover                              # 显示覆盖率
go test -coverprofile=cover.out             # 生成覆盖率文件
go tool cover -html=cover.out               # 浏览器可视化查看
```

## 13.7 性能分析（pprof）

```go
import (
    "os"
    "runtime/pprof"
)

// CPU 分析
f, _ := os.Create("cpu.prof")
pprof.StartCPUProfile(f)
defer pprof.StopCPUProfile()
// ... 运行需要分析的代码
```

分析：

```bash
go test -cpuprofile=cpu.prof -bench=.
go tool pprof cpu.prof
```

## 13.8 竞态检测

并发代码务必用 `-race` 检测数据竞争：

```bash
go test -race
go run -race main.go
go build -race
```

## 13.9 性能优化建议

1. **先测量再优化**：用 benchmark 和 pprof 定位瓶颈，避免过早优化
2. **减少内存分配**：复用对象（`sync.Pool`）、预分配切片容量
3. **字符串拼接**：大量拼接用 `strings.Builder`
4. **避免不必要的复制**：大结构体用指针传递
5. **合理使用并发**：CPU 密集任务并发才有收益，注意 goroutine 开销

```go
// 预分配容量，避免多次扩容
s := make([]int, 0, 1000)
for i := 0; i < 1000; i++ {
    s = append(s, i)
}
```

## 本章小结

掌握了单元测试、表驱动测试、基准测试、覆盖率与性能分析。下一章综合实战。

⬅️ 上一章：[12 - 文件与 IO](../12-文件与IO/README.md)
➡️ 下一章：[14 - 项目实战](../14-项目实战/README.md)
