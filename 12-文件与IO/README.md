# 第 12 章 文件与 IO

## 12.1 读取文件

### 一次性读取整个文件

```go
import "os"

data, err := os.ReadFile("test.txt")
if err != nil {
    log.Fatal(err)
}
fmt.Println(string(data))
```

### 逐行读取（大文件推荐）

```go
import (
    "bufio"
    "os"
)

file, err := os.Open("test.txt")
if err != nil {
    log.Fatal(err)
}
defer file.Close()

scanner := bufio.NewScanner(file)
for scanner.Scan() {
    line := scanner.Text()
    fmt.Println(line)
}
if err := scanner.Err(); err != nil {
    log.Fatal(err)
}
```

## 12.2 写入文件

### 一次性写入

```go
data := []byte("Hello, Go!\n")
err := os.WriteFile("output.txt", data, 0644)
```

### 使用 bufio 缓冲写入

```go
file, _ := os.Create("output.txt")
defer file.Close()

writer := bufio.NewWriter(file)
writer.WriteString("第一行\n")
writer.WriteString("第二行\n")
writer.Flush()  // 必须 Flush 才真正写入
```

### 追加写入

```go
file, _ := os.OpenFile("log.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
defer file.Close()
file.WriteString("追加内容\n")
```

## 12.3 文件操作

```go
os.Create("new.txt")             // 创建文件
os.Remove("file.txt")            // 删除文件
os.Rename("old.txt", "new.txt")  // 重命名/移动
os.Mkdir("dir", 0755)            // 创建目录
os.MkdirAll("a/b/c", 0755)       // 递归创建目录
os.RemoveAll("dir")              // 递归删除

// 检查文件是否存在
if _, err := os.Stat("file.txt"); os.IsNotExist(err) {
    fmt.Println("文件不存在")
}

// 获取文件信息
info, _ := os.Stat("file.txt")
fmt.Println(info.Size(), info.ModTime())
```

## 12.4 遍历目录

```go
import "path/filepath"

// 遍历目录树
filepath.Walk("./mydir", func(path string, info os.FileInfo, err error) error {
    if err != nil {
        return err
    }
    fmt.Println(path)
    return nil
})

// 读取目录内容
entries, _ := os.ReadDir("./mydir")
for _, entry := range entries {
    fmt.Println(entry.Name(), entry.IsDir())
}
```

## 12.5 io 与 io/ioutil 核心接口

Go 的 IO 抽象基于 `io.Reader` 和 `io.Writer` 接口：

```go
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}
```

### io.Copy — 流式拷贝

```go
src, _ := os.Open("source.txt")
defer src.Close()
dst, _ := os.Create("dest.txt")
defer dst.Close()

io.Copy(dst, src)  // 高效拷贝，不占大量内存
```

## 12.6 路径处理

```go
import "path/filepath"

filepath.Join("dir", "sub", "file.txt")  // 跨平台拼接路径
filepath.Base("/a/b/c.txt")               // "c.txt"
filepath.Dir("/a/b/c.txt")                // "/a/b"
filepath.Ext("file.txt")                  // ".txt"
filepath.Abs("./file.txt")                // 绝对路径
```

## 12.7 完整示例：复制并统计行数

```go
package main

import (
    "bufio"
    "fmt"
    "os"
)

func countLines(filename string) (int, error) {
    file, err := os.Open(filename)
    if err != nil {
        return 0, fmt.Errorf("打开文件失败: %w", err)
    }
    defer file.Close()

    count := 0
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        count++
    }
    return count, scanner.Err()
}

func main() {
    n, err := countLines("test.txt")
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    fmt.Printf("共 %d 行\n", n)
}
```

## 本章小结

掌握了文件读写、目录操作、IO 接口与路径处理。下一章学习测试与性能。

⬅️ 上一章：[11 - 常用标准库](../11-常用标准库/README.md)
➡️ 下一章：[13 - 测试与性能](../13-测试与性能/README.md)
