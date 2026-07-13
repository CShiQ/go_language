# 第 2 章 基础语法

## 2.1 变量声明

### 标准声明

```go
var name string = "Go"
var age int = 15
```

### 类型推断

```go
var name = "Go"    // 自动推断为 string
var age = 15       // 自动推断为 int
```

### 短变量声明（仅函数内）

```go
name := "Go"
age := 15
```

### 批量声明

```go
var (
    name string = "Go"
    age  int    = 15
    ok   bool   = true
)
```

> ⚠️ 声明的变量必须被使用，否则编译报错。

## 2.2 常量

```go
const Pi = 3.14159
const (
    StatusOK    = 200
    StatusError = 500
)
```

### iota 枚举

`iota` 在 const 块中从 0 开始自增：

```go
const (
    Sunday = iota // 0
    Monday        // 1
    Tuesday       // 2
    Wednesday     // 3
)
```

## 2.3 基本数据类型

| 类别 | 类型 |
| --- | --- |
| 整型 | `int`, `int8`, `int16`, `int32`, `int64`, `uint` 等 |
| 浮点 | `float32`, `float64` |
| 复数 | `complex64`, `complex128` |
| 布尔 | `bool` |
| 字符串 | `string` |
| 字符 | `byte`（uint8 别名）, `rune`（int32 别名） |

### 零值

未初始化的变量拥有零值：

- 数值类型：`0`
- 布尔类型：`false`
- 字符串：`""`
- 指针/slice/map/channel：`nil`

## 2.4 字符串

```go
s := "Hello, 世界"
fmt.Println(len(s))            // 字节长度 13
fmt.Println([]rune(s))         // 转为 rune 切片
for i, c := range s {          // 按 rune 遍历
    fmt.Printf("%d: %c\n", i, c)
}
```

### 字符串拼接

```go
a := "Hello" + ", " + "Go"

// 高效拼接大量字符串用 strings.Builder
var sb strings.Builder
sb.WriteString("Hello")
sb.WriteString(", Go")
result := sb.String()
```

## 2.5 类型转换

Go 不支持隐式转换，必须显式转换：

```go
var i int = 100
var f float64 = float64(i)
var u uint = uint(f)

// 字符串与数字转换用 strconv
import "strconv"
n, _ := strconv.Atoi("123")     // string -> int
s := strconv.Itoa(123)          // int -> string
```

## 2.6 运算符

- 算术：`+ - * / % ++ --`
- 关系：`== != > < >= <=`
- 逻辑：`&& || !`
- 位运算：`& | ^ << >> &^`

## 2.7 格式化输出

```go
fmt.Printf("%d\n", 42)      // 整数
fmt.Printf("%s\n", "hi")    // 字符串
fmt.Printf("%f\n", 3.14)    // 浮点
fmt.Printf("%v\n", anyVal)  // 默认格式
fmt.Printf("%+v\n", struct) // 带字段名
fmt.Printf("%T\n", val)     // 类型
fmt.Printf("%t\n", true)    // 布尔
```

## 本章小结

掌握了变量、常量、基本类型、字符串与格式化输出。下一章学习流程控制。

⬅️ 上一章：[01 - 环境搭建与入门](../01-环境搭建与入门/README.md)
➡️ 下一章：[03 - 流程控制](../03-流程控制/README.md)
