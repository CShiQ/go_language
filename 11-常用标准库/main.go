// 第 11 章：常用标准库 —— 代码演示
//
// 运行方式：go run main.go
//
// 本文件演示：strings、strconv、math、time、encoding/json、
// os、sort、regexp 等高频标准库。
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// User 用于演示 JSON 序列化
type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	// ==================== 11.2 strings ====================
	fmt.Println("===== 11.2 strings 字符串处理 =====")
	fmt.Println("Contains:", strings.Contains("hello", "ell"))       // true
	fmt.Println("HasPrefix:", strings.HasPrefix("golang", "go"))     // true
	fmt.Println("HasSuffix:", strings.HasSuffix("test.go", ".go"))   // true
	fmt.Println("Index:", strings.Index("chicken", "ken"))           // 4
	fmt.Println("ReplaceAll:", strings.ReplaceAll("aaa", "a", "b"))  // bbb
	fmt.Println("Split:", strings.Split("a,b,c", ","))               // [a b c]
	fmt.Println("Join:", strings.Join([]string{"a", "b"}, "-"))      // a-b
	fmt.Println("ToUpper:", strings.ToUpper("go"))                   // GO
	fmt.Println("TrimSpace:", strconv.Quote(strings.TrimSpace("  hi  "))) // "hi"
	fmt.Println("Repeat:", strings.Repeat("ab", 3))                  // ababab
	fmt.Println("Fields:", strings.Fields("a b  c"))                 // [a b c]

	// ==================== 11.3 strconv ====================
	fmt.Println("\n===== 11.3 strconv 类型转换 =====")
	i, _ := strconv.Atoi("123")             // string -> int
	s := strconv.Itoa(456)                  // int -> string
	f, _ := strconv.ParseFloat("3.14", 64)  // string -> float64
	b, _ := strconv.ParseBool("true")       // string -> bool
	hex := strconv.FormatInt(255, 16)       // int -> 十六进制字符串
	fmt.Printf("Atoi=%d, Itoa=%q, ParseFloat=%.2f, ParseBool=%t, FormatInt(255,16)=%s\n",
		i, s, f, b, hex)

	// ==================== 11.4 math ====================
	fmt.Println("\n===== 11.4 math 数学运算 =====")
	fmt.Printf("Abs(-3.5)=%.1f, Max(3,7)=%.0f, Min(3,7)=%.0f\n",
		math.Abs(-3.5), math.Max(3, 7), math.Min(3, 7))
	fmt.Printf("Pow(2,10)=%.0f, Sqrt(16)=%.0f, Ceil(3.2)=%.0f, Floor(3.8)=%.0f\n",
		math.Pow(2, 10), math.Sqrt(16), math.Ceil(3.2), math.Floor(3.8))
	fmt.Printf("Pi=%.5f\n", math.Pi)

	// ==================== 11.5 time ====================
	fmt.Println("\n===== 11.5 time 时间处理 =====")
	// 用固定参考时间构造一个确定的时间，保证每次运行输出一致
	t := time.Date(2026, 7, 13, 15, 4, 5, 0, time.UTC)
	// Go 的时间格式化用固定参考时间：2006-01-02 15:04:05
	fmt.Println("Format:", t.Format("2006-01-02 15:04:05"))
	fmt.Println("Format:", t.Format("2006/01/02"))
	fmt.Println("加一天:", t.Add(24*time.Hour).Format("2006-01-02"))
	// 解析字符串为时间
	parsed, _ := time.Parse("2006-01-02", "2026-01-01")
	fmt.Println("两个日期相差天数:", int(t.Sub(parsed).Hours()/24))

	// ==================== 11.6 encoding/json ====================
	fmt.Println("\n===== 11.6 encoding/json =====")
	u := User{Name: "Alice", Age: 30}
	data, _ := json.Marshal(u) // 序列化：结构体 -> JSON
	fmt.Println("Marshal:", string(data))
	indented, _ := json.MarshalIndent(u, "", "  ") // 带缩进
	fmt.Println("MarshalIndent:\n" + string(indented))
	var u2 User
	json.Unmarshal([]byte(`{"name":"Bob","age":25}`), &u2) // 反序列化：JSON -> 结构体
	fmt.Printf("Unmarshal: %+v\n", u2)

	// ==================== 11.7 os ====================
	fmt.Println("\n===== 11.7 os 操作系统交互 =====")
	wd, _ := os.Getwd()
	fmt.Println("当前工作目录:", wd)
	fmt.Println("程序名(os.Args[0])包含 :", strings.Contains(os.Args[0], "ch11") || len(os.Args) > 0)
	os.Setenv("MY_KEY", "my_value")
	fmt.Println("读取自设环境变量 MY_KEY =", os.Getenv("MY_KEY"))

	// ==================== 11.8 sort ====================
	fmt.Println("\n===== 11.8 sort 排序 =====")
	nums := []int{3, 1, 4, 1, 5, 9, 2, 6}
	sort.Ints(nums) // 升序排序
	fmt.Println("Ints 升序:", nums)
	strs := []string{"banana", "apple", "cherry"}
	sort.Strings(strs)
	fmt.Println("Strings 排序:", strs)
	// 自定义排序：按字符串长度降序
	words := []string{"go", "python", "c", "rust"}
	sort.Slice(words, func(i, j int) bool {
		return len(words[i]) > len(words[j])
	})
	fmt.Println("Slice 按长度降序:", words)

	// ==================== 11.9 regexp ====================
	fmt.Println("\n===== 11.9 regexp 正则表达式 =====")
	re := regexp.MustCompile(`\d+`) // 匹配一个或多个数字
	fmt.Println("MatchString:", re.MatchString("abc123"))         // true
	fmt.Println("FindString:", re.FindString("abc123def"))        // 123
	fmt.Println("FindAllString:", re.FindAllString("a1b2c3", -1)) // [1 2 3]
	fmt.Println("ReplaceAllString:", re.ReplaceAllString("a1b2", "X")) // aXbX
}
