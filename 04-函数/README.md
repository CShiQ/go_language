# 第 4 章 函数

## 4.1 函数定义

```go
func 函数名(参数列表) 返回值类型 {
    函数体
}
```

示例：

```go
func add(a int, b int) int {
    return a + b
}

// 相同类型参数可合并
func add(a, b int) int {
    return a + b
}
```

## 4.2 多返回值

Go 函数支持返回多个值，常用于返回结果与错误：

```go
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("除数不能为零")
    }
    return a / b, nil
}

result, err := divide(10, 2)
if err != nil {
    fmt.Println(err)
}
```

## 4.3 命名返回值

```go
func split(sum int) (x, y int) {
    x = sum * 4 / 9
    y = sum - x
    return  // 裸返回，自动返回 x, y
}
```

## 4.4 可变参数

```go
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}

sum(1, 2, 3)          // 6
sum([]int{1, 2, 3}...) // 切片展开传入
```

## 4.5 函数作为值与参数

函数是一等公民，可赋值给变量、作为参数传递：

```go
// 赋值给变量
add := func(a, b int) int { return a + b }
fmt.Println(add(1, 2))

// 作为参数
func apply(f func(int, int) int, a, b int) int {
    return f(a, b)
}
apply(add, 3, 4)  // 7
```

## 4.6 匿名函数与闭包

```go
// 匿名函数立即执行
func() {
    fmt.Println("匿名函数")
}()

// 闭包：捕获外部变量
func counter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

c := counter()
fmt.Println(c()) // 1
fmt.Println(c()) // 2
fmt.Println(c()) // 3
```

## 4.7 递归

```go
func factorial(n int) int {
    if n <= 1 {
        return 1
    }
    return n * factorial(n-1)
}
```

## 4.8 panic 与 recover

```go
func safeDivide(a, b int) (result int) {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("恢复:", r)
            result = 0
        }
    }()
    return a / b  // b=0 会 panic
}
```

- `panic`：触发运行时异常，中断正常流程
- `recover`：在 defer 中捕获 panic，恢复执行
- 仅在真正异常时使用，一般错误用 error 返回

## 本章小结

掌握了函数定义、多返回值、可变参数、闭包与 panic/recover。下一章学习复合数据类型。

⬅️ 上一章：[03 - 流程控制](../03-流程控制/README.md)
➡️ 下一章：[05 - 复合数据类型](../05-复合数据类型/README.md)
