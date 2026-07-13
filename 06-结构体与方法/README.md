# 第 6 章 结构体与方法

## 6.1 结构体定义

结构体是自定义的复合类型，聚合多个字段：

```go
type Person struct {
    Name string
    Age  int
    Email string
}
```

## 6.2 创建结构体实例

```go
// 方式1：字段名初始化（推荐）
p := Person{Name: "Alice", Age: 30}

// 方式2：按顺序初始化
p := Person{"Bob", 25, "bob@x.com"}

// 方式3：先声明后赋值
var p Person
p.Name = "Carol"

// 方式4：指针
p := &Person{Name: "Dave"}
```

## 6.3 访问与修改字段

```go
fmt.Println(p.Name)
p.Age = 31

// 通过指针访问（Go 自动解引用）
pp := &p
pp.Name = "New"   // 等价于 (*pp).Name
```

## 6.4 方法

方法是绑定到类型的函数，通过接收者（receiver）声明：

```go
type Rectangle struct {
    Width, Height float64
}

// 值接收者
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

// 指针接收者（可修改原对象）
func (r *Rectangle) Scale(factor float64) {
    r.Width *= factor
    r.Height *= factor
}

rect := Rectangle{3, 4}
fmt.Println(rect.Area())  // 12
rect.Scale(2)             // 修改自身
```

### 值接收者 vs 指针接收者

| 接收者 | 特点 | 使用场景 |
| --- | --- | --- |
| 值接收者 | 操作副本，不改原对象 | 只读、小结构体 |
| 指针接收者 | 操作原对象，可修改 | 需修改、大结构体避免复制 |

> 经验法则：如果任一方法需要指针接收者，所有方法都用指针接收者，保持一致。

## 6.5 结构体嵌套与组合

Go 通过组合而非继承实现代码复用：

```go
type Animal struct {
    Name string
}

func (a Animal) Speak() string {
    return a.Name + " makes a sound"
}

// 嵌入 Animal（匿名字段）
type Dog struct {
    Animal        // 嵌入
    Breed  string
}

dog := Dog{Animal{"Rex"}, "Husky"}
fmt.Println(dog.Name)     // 直接访问嵌入字段
fmt.Println(dog.Speak())  // 直接调用嵌入方法
```

## 6.6 结构体标签（Tag）

常用于序列化，如 JSON：

```go
type User struct {
    Name  string `json:"name"`
    Email string `json:"email,omitempty"`
    Age   int    `json:"-"`  // 忽略该字段
}
```

## 6.7 匿名结构体

```go
config := struct {
    Host string
    Port int
}{
    Host: "localhost",
    Port: 8080,
}
```

## 本章小结

掌握了结构体定义、方法、组合与标签。下一章学习 Go 的核心特性——接口。

⬅️ 上一章：[05 - 复合数据类型](../05-复合数据类型/README.md)
➡️ 下一章：[07 - 接口](../07-接口/README.md)
