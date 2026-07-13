# 第 8 章 错误处理

## 8.1 Go 的错误处理哲学

Go 不使用异常机制，而是将错误作为**普通返回值**显式处理。这使错误处理路径清晰可见。

```go
result, err := doSomething()
if err != nil {
    // 处理错误
    return err
}
// 使用 result
```

## 8.2 error 接口

```go
type error interface {
    Error() string
}
```

任何实现了 `Error() string` 方法的类型都是 error。

## 8.3 创建错误

### errors.New

```go
import "errors"

func check(age int) error {
    if age < 0 {
        return errors.New("年龄不能为负数")
    }
    return nil
}
```

### fmt.Errorf（带格式化）

```go
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, fmt.Errorf("除数为零: a=%d", a)
    }
    return a / b, nil
}
```

## 8.4 自定义错误类型

```go
type ValidationError struct {
    Field string
    Msg   string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("字段 %s 验证失败: %s", e.Field, e.Msg)
}

func validate(name string) error {
    if name == "" {
        return &ValidationError{Field: "name", Msg: "不能为空"}
    }
    return nil
}
```

## 8.5 错误包装（Wrapping）

Go 1.13+ 支持用 `%w` 包装错误，保留错误链：

```go
func readConfig() error {
    err := openFile()
    if err != nil {
        return fmt.Errorf("读取配置失败: %w", err)  // 包装
    }
    return nil
}
```

### errors.Is 与 errors.As

```go
import "errors"

var ErrNotFound = errors.New("未找到")

// errors.Is：判断错误链中是否包含某个错误
if errors.Is(err, ErrNotFound) {
    fmt.Println("资源不存在")
}

// errors.As：提取错误链中的特定类型
var valErr *ValidationError
if errors.As(err, &valErr) {
    fmt.Println("验证错误字段:", valErr.Field)
}
```

## 8.6 哨兵错误（Sentinel Error）

预定义的错误变量，供调用方比较：

```go
var (
    ErrNotFound   = errors.New("not found")
    ErrPermission = errors.New("permission denied")
)

if errors.Is(err, ErrNotFound) {
    // 特定处理
}
```

## 8.7 错误处理最佳实践

1. **不要忽略错误**：至少记录日志，避免 `_ = err`
2. **只处理一次**：不要既记录日志又返回错误
3. **添加上下文**：用 `%w` 包装时说明发生了什么
4. **哨兵错误用于可预期的错误**：如文件不存在
5. **panic 仅用于不可恢复的错误**：如程序初始化失败

```go
// 好的做法：逐层添加上下文
func processUser(id int) error {
    user, err := fetchUser(id)
    if err != nil {
        return fmt.Errorf("处理用户 %d: %w", id, err)
    }
    // ...
    return nil
}
```

## 8.8 panic 与 recover 回顾

```go
func mustParse(s string) int {
    n, err := strconv.Atoi(s)
    if err != nil {
        panic(fmt.Sprintf("无法解析: %s", s))
    }
    return n
}

// 在合适的边界捕获
func safeRun() {
    defer func() {
        if r := recover(); r != nil {
            log.Printf("捕获 panic: %v", r)
        }
    }()
    mustParse("abc")
}
```

## 本章小结

掌握了 Go 的错误处理机制、错误包装、errors.Is/As 与最佳实践。下一章学习最激动人心的并发编程。

⬅️ 上一章：[07 - 接口](../07-接口/README.md)
➡️ 下一章：[09 - 并发编程](../09-并发编程/README.md)
