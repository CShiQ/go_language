// 第 6 章：结构体与方法 —— 代码演示
//
// 运行方式：go run main.go
//
// 本文件演示：结构体定义与创建、字段访问、方法（值/指针接收者）、
// 结构体嵌套组合、结构体标签（JSON）、匿名结构体。
package main

import (
	"encoding/json"
	"fmt"
)

// ==================== 6.1 结构体定义 ====================

// Person 聚合了多个不同类型的字段
type Person struct {
	Name  string
	Age   int
	Email string
}

// ==================== 6.4 方法 ====================

// Rectangle 矩形
type Rectangle struct {
	Width, Height float64
}

// Area 值接收者：操作的是副本，不会修改原对象，适合只读操作
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Scale 指针接收者：操作原对象，可以修改字段
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

// ==================== 6.5 结构体嵌套与组合 ====================

// Animal 基础类型
type Animal struct {
	Name string
}

// Speak 是 Animal 的方法
func (a Animal) Speak() string {
	return a.Name + " 发出了声音"
}

// Dog 通过「嵌入」Animal 实现组合（而非继承）
type Dog struct {
	Animal        // 匿名字段：嵌入 Animal
	Breed  string // 自己的字段
}

// ==================== 6.6 结构体标签 ====================

// User 字段后的反引号内容是「标签」，常用于控制 JSON 序列化
type User struct {
	Name  string `json:"name"`            // 序列化为 "name"
	Email string `json:"email,omitempty"` // 为空时忽略该字段
	Age   int    `json:"-"`               // "-" 表示不序列化
}

func main() {
	// ==================== 6.2 创建结构体实例 ====================
	fmt.Println("===== 6.2 创建结构体 =====")
	p1 := Person{Name: "Alice", Age: 30, Email: "alice@x.com"} // 字段名初始化（推荐）
	p2 := Person{"Bob", 25, "bob@x.com"}                       // 按顺序初始化
	var p3 Person                                              // 先声明（各字段为零值）
	p3.Name = "Carol"                                          // 后赋值
	p4 := &Person{Name: "Dave"}                                // 指针，其余字段为零值
	fmt.Printf("p1=%+v\n", p1)                                 // %+v 带字段名打印
	fmt.Printf("p2=%+v\n", p2)
	fmt.Printf("p3=%+v\n", p3)
	fmt.Printf("p4=%+v（指针自动解引用打印）\n", p4)

	// ==================== 6.3 访问与修改字段 ====================
	fmt.Println("\n===== 6.3 访问与修改字段 =====")
	fmt.Println("p1.Name =", p1.Name)
	p1.Age = 31
	fmt.Println("修改后 p1.Age =", p1.Age)
	pp := &p1
	pp.Name = "Alice2" // 通过指针访问字段，Go 自动解引用，等价于 (*pp).Name
	fmt.Println("通过指针修改后 p1.Name =", p1.Name)

	// ==================== 6.4 方法 ====================
	fmt.Println("\n===== 6.4 方法 =====")
	rect := Rectangle{Width: 3, Height: 4}
	fmt.Printf("矩形 %v 面积 = %.1f\n", rect, rect.Area())
	rect.Scale(2) // 指针接收者方法，会修改 rect 本身
	fmt.Printf("放大 2 倍后 = %v, 面积 = %.1f\n", rect, rect.Area())

	// ==================== 6.5 组合 ====================
	fmt.Println("\n===== 6.5 结构体组合 =====")
	dog := Dog{Animal: Animal{Name: "Rex"}, Breed: "哈士奇"}
	fmt.Println("dog.Name  =", dog.Name)    // 直接访问嵌入字段，无需 dog.Animal.Name
	fmt.Println("dog.Speak =", dog.Speak()) // 直接调用嵌入的方法
	fmt.Println("dog.Breed =", dog.Breed)

	// ==================== 6.6 结构体标签与 JSON ====================
	fmt.Println("\n===== 6.6 结构体标签（JSON）=====")
	u := User{Name: "Tom", Age: 20} // Email 为空、Age 被忽略
	data, _ := json.Marshal(u)
	// 结果：Age 因 "-" 不出现；Email 因 omitempty 且为空不出现
	fmt.Println("JSON 序列化:", string(data))

	// ==================== 6.7 匿名结构体 ====================
	fmt.Println("\n===== 6.7 匿名结构体 =====")
	// 无需预先定义类型，直接声明并初始化，常用于临时配置
	config := struct {
		Host string
		Port int
	}{
		Host: "localhost",
		Port: 8080,
	}
	fmt.Printf("匿名结构体 config = %+v\n", config)
}
