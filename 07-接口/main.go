// 第 7 章：接口 —— 代码演示
//
// 运行方式：go run main.go
//
// 本文件演示：接口定义与隐式实现、多态、空接口 any、
// 类型断言、类型 switch、Stringer 接口、接口组合。
package main

import (
	"fmt"
	"math"
)

// ==================== 7.1 接口定义 ====================

// Shape 定义一组方法签名。任何实现了这些方法的类型都自动满足该接口
type Shape interface {
	Area() float64
	Perimeter() float64
}

// ==================== 7.2 隐式实现 ====================

// Circle 圆形
type Circle struct {
	Radius float64
}

// Circle 实现了 Area 和 Perimeter，因此自动满足 Shape 接口（无需显式声明）
func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

// Rectangle 矩形，同样隐式实现了 Shape
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

// ==================== 7.3 多态 ====================

// describe 接收接口类型，可处理任何实现了 Shape 的具体类型
func describe(s Shape) {
	fmt.Printf("  面积: %.2f, 周长: %.2f\n", s.Area(), s.Perimeter())
}

// ==================== 7.6 类型 switch ====================

// classify 用类型 switch 判断接口值的具体类型
func classify(i any) {
	switch v := i.(type) { // i.(type) 只能用在 switch 中
	case int:
		fmt.Printf("  整数: %d\n", v)
	case string:
		fmt.Printf("  字符串: %q\n", v)
	case bool:
		fmt.Printf("  布尔: %t\n", v)
	default:
		fmt.Printf("  未知类型: %T\n", v)
	}
}

// ==================== 7.7 Stringer 接口 ====================

// Point 实现 fmt.Stringer 接口（String() string），自定义打印格式
type Point struct {
	X, Y int
}

func (p Point) String() string {
	return fmt.Sprintf("(%d, %d)", p.X, p.Y)
}

func main() {
	// ==================== 7.2 隐式实现 ====================
	fmt.Println("===== 7.2 隐式实现 =====")
	var s Shape = Circle{Radius: 5} // Circle 可直接赋值给 Shape 接口变量
	fmt.Printf("圆的面积: %.2f\n", s.Area())

	// ==================== 7.3 多态 ====================
	fmt.Println("\n===== 7.3 多态 =====")
	shapes := []Shape{ // 切片中可放入不同的具体类型，只要都满足 Shape
		Circle{Radius: 3},
		Rectangle{Width: 4, Height: 5},
	}
	for _, shape := range shapes {
		describe(shape) // 同一个函数处理不同类型
	}

	// ==================== 7.4 空接口 any ====================
	fmt.Println("\n===== 7.4 空接口 any =====")
	var x any // any 是 interface{} 的别名（Go 1.18+），可持有任意类型
	x = 42
	fmt.Printf("x = %v (%T)\n", x, x)
	x = "hello"
	fmt.Printf("x = %v (%T)\n", x, x)
	x = []int{1, 2, 3}
	fmt.Printf("x = %v (%T)\n", x, x)

	// ==================== 7.5 类型断言 ====================
	fmt.Println("\n===== 7.5 类型断言 =====")
	var i any = "hello"
	str := i.(string) // 断言为 string（若类型不符会 panic）
	fmt.Println("断言得到:", str)
	// 安全断言：第二个返回值 ok 表示是否成功，避免 panic
	if s, ok := i.(string); ok {
		fmt.Println("是字符串:", s)
	}
	if n, ok := i.(int); !ok {
		fmt.Println("不是 int，安全断言返回零值:", n)
	}

	// ==================== 7.6 类型 switch ====================
	fmt.Println("\n===== 7.6 类型 switch =====")
	classify(100)
	classify("go")
	classify(true)
	classify(3.14)

	// ==================== 7.7 Stringer ====================
	fmt.Println("\n===== 7.7 Stringer 接口 =====")
	// 因为 Point 实现了 String()，fmt 打印时会自动调用它
	fmt.Println("自定义打印格式:", Point{1, 2}) // 输出 (1, 2)
}
