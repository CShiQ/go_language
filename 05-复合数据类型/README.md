# 第 5 章 复合数据类型

## 5.1 数组（Array）

固定长度，长度是类型的一部分：

```go
var arr [5]int                    // 长度 5 的零值数组
arr := [3]int{1, 2, 3}            // 初始化
arr := [...]int{1, 2, 3, 4}       // 自动推断长度
arr := [5]int{0: 10, 4: 50}       // 指定索引赋值

fmt.Println(len(arr))             // 长度
```

> 数组是值类型，赋值和传参会复制整个数组。

## 5.2 切片（Slice）⭐

切片是对数组的引用，长度可变，实际开发中最常用：

```go
s := []int{1, 2, 3}               // 字面量创建
s := make([]int, 3)               // 长度 3
s := make([]int, 3, 10)           // 长度 3，容量 10
```

### 常用操作

```go
s = append(s, 4)                  // 追加元素
s = append(s, 5, 6, 7)            // 追加多个
s = append(s, other...)           // 追加另一切片

sub := s[1:3]                     // 切片 [1,3)
sub := s[:2]                      // 前两个
sub := s[2:]                      // 从索引2到末尾

fmt.Println(len(s), cap(s))       // 长度、容量
```

### 切片拷贝

```go
dst := make([]int, len(src))
copy(dst, src)                    // 深拷贝，避免共享底层数组
```

### 三索引切片

```go
s := arr[1:3:4]                   // low:high:max，控制容量
```

## 5.3 映射（Map）⭐

键值对集合，无序：

```go
m := map[string]int{
    "apple":  5,
    "banana": 3,
}
m := make(map[string]int)         // 空 map

m["cherry"] = 8                   // 添加/修改
delete(m, "apple")                // 删除

// 判断键是否存在
value, ok := m["banana"]
if ok {
    fmt.Println(value)
}

// 遍历（顺序随机）
for key, value := range m {
    fmt.Println(key, value)
}
```

> ⚠️ 未初始化的 nil map 不能写入，会 panic。

## 5.4 指针

```go
x := 10
p := &x                           // 取地址
fmt.Println(*p)                   // 解引用，输出 10
*p = 20                           // 通过指针修改
fmt.Println(x)                    // 20

// new 创建指针
p := new(int)                     // 指向零值 int
*p = 100
```

Go 没有指针运算，指针更安全。

## 5.5 值类型 vs 引用类型

| 类型 | 传递方式 |
| --- | --- |
| 数组、结构体、基本类型 | 值传递（复制） |
| 切片、map、channel | 引用传递（共享底层） |

修改切片示例：

```go
func modify(s []int) {
    s[0] = 100  // 会影响原切片
}
```

## 本章小结

掌握了数组、切片、map、指针及值/引用类型区别。基础篇结束，进入进阶篇。

⬅️ 上一章：[04 - 函数](../04-函数/README.md)
➡️ 下一章：[06 - 结构体与方法](../06-结构体与方法/README.md)
