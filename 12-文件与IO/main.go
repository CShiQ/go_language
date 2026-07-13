// 第 12 章：文件与 IO —— 代码演示
//
// 运行方式：go run main.go
//
// 本示例会在系统临时目录中创建演示文件，运行结束后自动清理，
// 不会污染项目目录。演示：文件读写、逐行读取、bufio 缓冲、
// 追加、文件信息、目录遍历、io.Copy、路径处理。
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	// 在系统临时目录下创建一个专属子目录，方便演示与清理
	dir, err := os.MkdirTemp("", "ch12demo") // 创建临时目录
	if err != nil {
		fmt.Println("创建临时目录失败:", err)
		return
	}
	defer os.RemoveAll(dir) // 程序结束时递归删除，清理现场
	fmt.Println("演示目录:", dir)

	file := filepath.Join(dir, "test.txt") // 跨平台拼接路径

	// ==================== 12.2 写入文件 ====================
	fmt.Println("\n===== 12.2 写入文件 =====")
	// 一次性写入
	content := []byte("第一行\n第二行\n第三行\n")
	if err := os.WriteFile(file, content, 0644); err != nil { // 0644 是权限
		fmt.Println("写入失败:", err)
		return
	}
	fmt.Println("已用 os.WriteFile 写入 test.txt")

	// 使用 bufio 缓冲写入
	bufFile := filepath.Join(dir, "buf.txt")
	f, _ := os.Create(bufFile)
	writer := bufio.NewWriter(f)
	writer.WriteString("缓冲写入第一行\n")
	writer.WriteString("缓冲写入第二行\n")
	writer.Flush() // 必须 Flush，缓冲区内容才真正落盘
	f.Close()
	fmt.Println("已用 bufio 缓冲写入 buf.txt")

	// 追加写入
	af, _ := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	af.WriteString("追加的一行\n")
	af.Close()
	fmt.Println("已追加一行到 test.txt")

	// ==================== 12.1 读取文件 ====================
	fmt.Println("\n===== 12.1 一次性读取整个文件 =====")
	data, _ := os.ReadFile(file)
	fmt.Print(string(data))

	fmt.Println("===== 12.1 逐行读取（大文件推荐）=====")
	rf, _ := os.Open(file)
	scanner := bufio.NewScanner(rf)
	lineNo := 1
	for scanner.Scan() { // 每次读取一行
		fmt.Printf("  第 %d 行: %s\n", lineNo, scanner.Text())
		lineNo++
	}
	rf.Close()

	// ==================== 12.3 文件信息与判断存在 ====================
	fmt.Println("\n===== 12.3 文件操作 =====")
	if info, err := os.Stat(file); err == nil {
		fmt.Printf("文件大小: %d 字节，修改时间: %s\n",
			info.Size(), info.ModTime().Format("2006-01-02 15:04:05"))
	}
	notExist := filepath.Join(dir, "nope.txt")
	if _, err := os.Stat(notExist); os.IsNotExist(err) {
		fmt.Println("nope.txt 不存在（用 os.IsNotExist 判断）")
	}

	// ==================== 12.5 io.Copy 流式拷贝 ====================
	fmt.Println("\n===== 12.5 io.Copy 流式拷贝 =====")
	src, _ := os.Open(file)
	destPath := filepath.Join(dir, "copy.txt")
	dst, _ := os.Create(destPath)
	n, _ := io.Copy(dst, src) // 高效拷贝，不会一次性把整个文件读入内存
	src.Close()
	dst.Close()
	fmt.Printf("io.Copy 拷贝了 %d 字节到 copy.txt\n", n)

	// ==================== 12.4 遍历目录 ====================
	fmt.Println("\n===== 12.4 遍历目录 =====")
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		fmt.Printf("  %s (是目录: %t)\n", entry.Name(), entry.IsDir())
	}

	// ==================== 12.6 路径处理 ====================
	fmt.Println("\n===== 12.6 路径处理 =====")
	p := "/a/b/c.txt"
	fmt.Println("Base:", filepath.Base(p)) // c.txt
	fmt.Println("Dir: ", filepath.Dir(p))  // /a/b
	fmt.Println("Ext: ", filepath.Ext(p))  // .txt

	fmt.Println("\n演示完毕，临时文件将被自动清理。")
}
