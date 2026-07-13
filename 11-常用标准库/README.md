# 第 11 章 常用标准库

Go 标准库功能丰富，本章介绍高频使用的包。完整文档见 https://pkg.go.dev/std

## 11.1 fmt — 格式化 IO

```go
fmt.Println("Hello")                    // 打印并换行
fmt.Printf("%s = %d\n", "age", 30)      // 格式化打印
s := fmt.Sprintf("%.2f", 3.14159)       // 格式化到字符串
fmt.Scanln(&name)                       // 读取输入
```

## 11.2 strings — 字符串处理

```go
strings.Contains("hello", "ell")        // true
strings.HasPrefix("golang", "go")       // true
strings.HasSuffix("test.go", ".go")     // true
strings.Index("chicken", "ken")         // 4
strings.Replace("aaa", "a", "b", 2)     // "bba"
strings.ReplaceAll("aaa", "a", "b")     // "bbb"
strings.Split("a,b,c", ",")             // ["a","b","c"]
strings.Join([]string{"a","b"}, "-")    // "a-b"
strings.ToUpper("go")                   // "GO"
strings.ToLower("GO")                   // "go"
strings.TrimSpace("  hi  ")             // "hi"
strings.Trim("##hi##", "#")             // "hi"
strings.Repeat("ab", 3)                 // "ababab"
strings.Fields("a b  c")                // ["a","b","c"]
```

## 11.3 strconv — 类型转换

```go
i, err := strconv.Atoi("123")           // string -> int
s := strconv.Itoa(456)                  // int -> string
f, err := strconv.ParseFloat("3.14", 64)
b, err := strconv.ParseBool("true")
s := strconv.FormatInt(255, 16)         // "ff"（十六进制）
```

## 11.4 math — 数学运算

```go
math.Abs(-3.5)      // 3.5
math.Max(3, 7)      // 7
math.Min(3, 7)      // 3
math.Pow(2, 10)     // 1024
math.Sqrt(16)       // 4
math.Ceil(3.2)      // 4
math.Floor(3.8)     // 3
math.Round(3.5)     // 4
math.MaxInt64       // 最大 int64
math.Pi             // 圆周率
```

## 11.5 time — 时间处理

```go
now := time.Now()                       // 当前时间
fmt.Println(now.Year(), now.Month())

// 格式化（Go 用固定参考时间：2006-01-02 15:04:05）
now.Format("2006-01-02 15:04:05")
now.Format("2006/01/02")

// 解析
t, _ := time.Parse("2006-01-02", "2026-07-13")

// 时间运算
now.Add(24 * time.Hour)                 // 加一天
now.Sub(other)                          // 时间差
time.Since(start)                       // 从 start 到现在

// 定时
time.Sleep(2 * time.Second)
ticker := time.NewTicker(1 * time.Second)
```

## 11.6 encoding/json — JSON 处理

```go
type User struct {
    Name string `json:"name"`
    Age  int    `json:"age"`
}

// 序列化（Marshal）
u := User{"Alice", 30}
data, _ := json.Marshal(u)              // {"name":"Alice","age":30}
data, _ := json.MarshalIndent(u, "", "  ") // 带缩进

// 反序列化（Unmarshal）
var u2 User
json.Unmarshal([]byte(`{"name":"Bob","age":25}`), &u2)
```

## 11.7 os — 操作系统交互

```go
os.Args                          // 命令行参数
os.Getenv("PATH")                // 读取环境变量
os.Setenv("KEY", "value")        // 设置环境变量
os.Exit(1)                       // 退出程序
wd, _ := os.Getwd()              // 当前工作目录
```

## 11.8 sort — 排序

```go
nums := []int{3, 1, 4, 1, 5}
sort.Ints(nums)                          // 升序排序 int
sort.Strings(strs)                       // 排序字符串
sort.Float64s(floats)                    // 排序浮点

// 自定义排序
people := []Person{...}
sort.Slice(people, func(i, j int) bool {
    return people[i].Age < people[j].Age
})
```

## 11.9 regexp — 正则表达式

```go
re := regexp.MustCompile(`\d+`)
re.MatchString("abc123")                 // true
re.FindString("abc123def")               // "123"
re.FindAllString("a1b2c3", -1)           // ["1","2","3"]
re.ReplaceAllString("a1b2", "X")         // "aXbX"
```

## 本章小结

熟悉了 Go 高频标准库。实际开发中善用 https://pkg.go.dev 查阅文档。下一章学习文件与 IO。

⬅️ 上一章：[10 - 包与模块](../10-包与模块/README.md)
➡️ 下一章：[12 - 文件与 IO](../12-文件与IO/README.md)
