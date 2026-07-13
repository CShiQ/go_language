// 第 14 章：项目实战 —— 待办事项 CLI（Todo List）
//
// 一个完整的命令行待办管理工具，综合运用前面所学：
// 结构体、方法、切片、map、错误处理、包组织、JSON、文件 IO。
//
// 目录结构：
//
//	14-项目实战/
//	├── go.mod
//	├── main.go              // 本文件：命令行入口与参数解析
//	├── task/
//	│   ├── task.go          // 任务模型与业务逻辑
//	│   └── task_test.go     // 单元测试
//	└── storage/
//	    └── storage.go       // JSON 文件持久化
//
// 使用方式：
//
//	go build -o todo              // 编译（Windows 下生成 todo.exe）
//	./todo add "学习 Go 语言"      // 添加任务
//	./todo add "写项目"
//	./todo list                   // 列出所有任务
//	./todo done 1                 // 标记任务 1 完成
//	./todo delete 2               // 删除任务 2
//
// 也可以不编译直接运行：
//
//	go run . add "学习 Go"
//	go run . list
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"todo/storage"
)

func main() {
	// os.Args[0] 是程序名，os.Args[1] 是第一个参数（命令）
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	// 每次运行先从文件加载已有任务
	tl, err := storage.Load()
	if err != nil {
		fmt.Println("加载失败:", err)
		return
	}

	command := os.Args[1]
	switch command {
	case "add":
		// add 需要第二个参数：任务标题
		if len(os.Args) < 3 {
			fmt.Println("请提供任务标题，例如: todo add \"学习 Go\"")
			return
		}
		t := tl.Add(os.Args[2])
		fmt.Printf("已添加任务 #%d: %s\n", t.ID, t.Title)

	case "list":
		// 列出所有任务
		if len(tl.Tasks) == 0 {
			fmt.Println("暂无任务，用 'todo add <标题>' 添加一个吧")
			return
		}
		fmt.Println("当前任务列表：")
		for _, t := range tl.Tasks {
			status := "[ ]" // 未完成
			if t.Done {
				status = "[x]" // 已完成
			}
			fmt.Printf("  %s #%d %s\n", status, t.ID, t.Title)
		}

	case "done":
		id, err := parseID()
		if err != nil {
			fmt.Println("错误:", err)
			return
		}
		if err := tl.Complete(id); err != nil {
			fmt.Println("错误:", err)
			return
		}
		fmt.Printf("任务 #%d 已标记完成\n", id)

	case "delete":
		id, err := parseID()
		if err != nil {
			fmt.Println("错误:", err)
			return
		}
		if err := tl.Delete(id); err != nil {
			fmt.Println("错误:", err)
			return
		}
		fmt.Printf("任务 #%d 已删除\n", id)

	default:
		printUsage()
		return
	}

	// 操作完成后把最新状态保存回文件
	if err := storage.Save(tl); err != nil {
		fmt.Println("保存失败:", err)
	}
}

// parseID 解析命令行中的任务 ID（第三个参数）
func parseID() (int, error) {
	if len(os.Args) < 3 {
		return 0, errors.New("请提供任务 ID，例如: todo done 1")
	}
	id, err := strconv.Atoi(os.Args[2])
	if err != nil {
		return 0, fmt.Errorf("无效的任务 ID: %q", os.Args[2])
	}
	return id, nil
}

// printUsage 打印用法说明
func printUsage() {
	fmt.Println(`Todo —— 命令行待办事项工具

用法:
  todo add <标题>     添加任务
  todo list           列出所有任务
  todo done <ID>      标记任务完成
  todo delete <ID>    删除任务

示例:
  todo add "学习 Go 语言"
  todo list
  todo done 1`)
}
