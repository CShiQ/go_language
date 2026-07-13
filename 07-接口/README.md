# 第 7 章 接口

## 7.1 接口定义

接口定义一组方法签名，是 Go 实现多态的核心：

```go
type Shape interface {
    Area() float64
    Perimeter() float64
}
```

## 7.2 隐式实现

Go 接口是**隐式实现**的——只要类型实现了接口的所有方法，即自动满足该接口，无需显式声明：

```go
type Circle struct {
    Radius float64
}

func (c Circle) Area() float64 {
    return 3.14159 * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
    return 2 * 3.14159 * c.Radius
}

// Circle 自动实现了 Shape 接口
var s Shape = Circle{Radius: 5}
fmt.Println(s.Area())
```

## 7.3 多态

```go
func describe(s Shape) {
    fmt.Printf("面积: %.2f, 周长: %.2f\n", s.Area(), s.Perimeter())
}

shapes := []Shape{
    Circle{Radius: 3},
    Rectangle{Width: 4, Height: 5},
}
for _, shape := range shapes {
    describe(shape)  // 同一函数处理不同类型
}
```

## 7.4 空接口

`interface{}`（或 Go 1.18+ 的 `any`）可以持有任意类型：

```go
var x interface{}
x = 42
x = "hello"
x = []int{1, 2, 3}

func printAny(v any) {
    fmt.Println(v)
}
```

## 7.5 类型断言

从接口值中取出具体类型：

```go
var i interface{} = "hello"

s := i.(string)          // 断言为 string
fmt.Println(s)

// 安全断言（避免 panic）
s, ok := i.(string)
if ok {
    fmt.Println("是字符串:", s)
}
```

## 7.6 类型 switch

```go
func describe(i interface{}) {
    switch v := i.(type) {
    case int:
        fmt.Println("整数:", v)
    case string:
        fmt.Println("字符串:", v)
    case bool:
        fmt.Println("布尔:", v)
    default:
        fmt.Printf("未知类型: %T\n", v)
    }
}
```

## 7.7 常用标准接口

### Stringer（自定义打印格式）

```go
type Point struct {
    X, Y int
}

func (p Point) String() string {
    return fmt.Sprintf("(%d, %d)", p.X, p.Y)
}

fmt.Println(Point{1, 2})  // 输出 (1, 2)
```

### error 接口

```go
type error interface {
    Error() string
}
```

## 7.8 接口组合

```go
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

// 组合多个接口
type ReadWriter interface {
    Reader
    Writer
}
```

## 7.9 接口最佳实践

- **接口宜小**：越小的接口越易实现和复用（如 `io.Reader` 只有一个方法）
- **接受接口，返回结构体**：函数参数用接口增加灵活性
- **在使用方定义接口**：而非实现方

## 本章小结

掌握了接口的隐式实现、多态、类型断言与组合。下一章学习错误处理。

⬅️ 上一章：[06 - 结构体与方法](../06-结构体与方法/README.md)
➡️ 下一章：[08 - 错误处理](../08-错误处理/README.md)
