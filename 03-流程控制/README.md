# 第 3 章 流程控制

## 3.1 if 条件语句

```go
if score >= 60 {
    fmt.Println("及格")
} else if score >= 40 {
    fmt.Println("补考")
} else {
    fmt.Println("不及格")
}
```

### 带初始化语句的 if

```go
if err := doSomething(); err != nil {
    fmt.Println("出错:", err)
}
// err 的作用域仅限 if 块内
```

## 3.2 for 循环

Go 只有 `for` 一种循环关键字。

### 标准三段式

```go
for i := 0; i < 10; i++ {
    fmt.Println(i)
}
```

### 类 while 用法

```go
n := 0
for n < 5 {
    n++
}
```

### 无限循环

```go
for {
    // 需要 break 退出
    break
}
```

### range 遍历

```go
nums := []int{10, 20, 30}
for index, value := range nums {
    fmt.Println(index, value)
}

// 只要索引
for i := range nums { }

// 只要值
for _, v := range nums { }
```

## 3.3 switch 语句

```go
switch day {
case "Mon", "Tue", "Wed", "Thu", "Fri":
    fmt.Println("工作日")
case "Sat", "Sun":
    fmt.Println("周末")
default:
    fmt.Println("未知")
}
```

> Go 的 switch 默认自动 break，不会贯穿到下一个 case。

### fallthrough 贯穿

```go
switch n {
case 1:
    fmt.Println("one")
    fallthrough  // 强制执行下一个 case
case 2:
    fmt.Println("two")
}
```

### 无表达式 switch（替代 if-else 链）

```go
switch {
case score >= 90:
    fmt.Println("优秀")
case score >= 60:
    fmt.Println("及格")
default:
    fmt.Println("不及格")
}
```

## 3.4 跳转语句

```go
// break：跳出循环
// continue：跳过本次迭代
for i := 0; i < 10; i++ {
    if i == 5 {
        break
    }
    if i%2 == 0 {
        continue
    }
    fmt.Println(i)
}
```

### 标签跳转

```go
outer:
for i := 0; i < 3; i++ {
    for j := 0; j < 3; j++ {
        if j == 2 {
            break outer  // 跳出外层循环
        }
    }
}
```

### goto（谨慎使用）

```go
i := 0
loop:
if i < 5 {
    fmt.Println(i)
    i++
    goto loop
}
```

## 3.5 defer 延迟执行

`defer` 语句会在函数返回前执行，常用于资源释放：

```go
func readFile() {
    f, _ := os.Open("test.txt")
    defer f.Close()  // 函数结束时自动关闭
    // ... 处理文件
}
```

多个 defer 按**后进先出**（LIFO）顺序执行：

```go
defer fmt.Println("1")
defer fmt.Println("2")
defer fmt.Println("3")
// 输出：3 2 1
```

## 本章小结

学习了 if、for、switch、跳转语句与 defer。下一章深入函数。

⬅️ 上一章：[02 - 基础语法](../02-基础语法/README.md)
➡️ 下一章：[04 - 函数](../04-函数/README.md)
