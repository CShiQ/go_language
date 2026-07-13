# 第 14 章 项目实战

本章通过一个完整的命令行工具项目，综合运用前面所学。

## 14.1 项目：待办事项 CLI（Todo List）

实现一个命令行待办管理工具，支持添加、列出、完成、删除任务，数据持久化到 JSON 文件。

### 项目结构

```
todo/
├── go.mod
├── main.go
├── task/
│   ├── task.go        # 任务模型与业务逻辑
│   └── task_test.go   # 单元测试
└── storage/
    └── storage.go     # 数据持久化
```

## 14.2 初始化项目

```bash
mkdir todo && cd todo
go mod init github.com/yourname/todo
```

## 14.3 任务模型 task/task.go

```go
package task

import (
    "errors"
    "time"
)

type Task struct {
    ID        int       `json:"id"`
    Title     string    `json:"title"`
    Done      bool      `json:"done"`
    CreatedAt time.Time `json:"created_at"`
}

type TaskList struct {
    Tasks  []Task `json:"tasks"`
    NextID int    `json:"next_id"`
}

// 添加任务
func (tl *TaskList) Add(title string) Task {
    task := Task{
        ID:        tl.NextID,
        Title:     title,
        Done:      false,
        CreatedAt: time.Now(),
    }
    tl.Tasks = append(tl.Tasks, task)
    tl.NextID++
    return task
}

// 标记完成
func (tl *TaskList) Complete(id int) error {
    for i := range tl.Tasks {
        if tl.Tasks[i].ID == id {
            tl.Tasks[i].Done = true
            return nil
        }
    }
    return errors.New("任务不存在")
}

// 删除任务
func (tl *TaskList) Delete(id int) error {
    for i := range tl.Tasks {
        if tl.Tasks[i].ID == id {
            tl.Tasks = append(tl.Tasks[:i], tl.Tasks[i+1:]...)
            return nil
        }
    }
    return errors.New("任务不存在")
}
```

## 14.4 持久化 storage/storage.go

```go
package storage

import (
    "encoding/json"
    "os"

    "github.com/yourname/todo/task"
)

const fileName = "tasks.json"

// 保存到文件
func Save(tl *task.TaskList) error {
    data, err := json.MarshalIndent(tl, "", "  ")
    if err != nil {
        return err
    }
    return os.WriteFile(fileName, data, 0644)
}

// 从文件加载
func Load() (*task.TaskList, error) {
    tl := &task.TaskList{NextID: 1}

    data, err := os.ReadFile(fileName)
    if os.IsNotExist(err) {
        return tl, nil  // 文件不存在返回空列表
    }
    if err != nil {
        return nil, err
    }

    if err := json.Unmarshal(data, tl); err != nil {
        return nil, err
    }
    return tl, nil
}
```

## 14.5 主程序 main.go

```go
package main

import (
    "fmt"
    "os"
    "strconv"

    "github.com/yourname/todo/storage"
)

func main() {
    if len(os.Args) < 2 {
        printUsage()
        return
    }

    tl, err := storage.Load()
    if err != nil {
        fmt.Println("加载失败:", err)
        return
    }

    command := os.Args[1]
    switch command {
    case "add":
        if len(os.Args) < 3 {
            fmt.Println("请提供任务标题")
            return
        }
        t := tl.Add(os.Args[2])
        fmt.Printf("已添加任务 #%d: %s\n", t.ID, t.Title)

    case "list":
        if len(tl.Tasks) == 0 {
            fmt.Println("暂无任务")
            return
        }
        for _, t := range tl.Tasks {
            status := "[ ]"
            if t.Done {
                status = "[x]"
            }
            fmt.Printf("%s #%d %s\n", status, t.ID, t.Title)
        }

    case "done":
        id, _ := strconv.Atoi(os.Args[2])
        if err := tl.Complete(id); err != nil {
            fmt.Println("错误:", err)
            return
        }
        fmt.Printf("任务 #%d 已完成\n", id)

    case "delete":
        id, _ := strconv.Atoi(os.Args[2])
        if err := tl.Delete(id); err != nil {
            fmt.Println("错误:", err)
            return
        }
        fmt.Printf("任务 #%d 已删除\n", id)

    default:
        printUsage()
        return
    }

    if err := storage.Save(tl); err != nil {
        fmt.Println("保存失败:", err)
    }
}

func printUsage() {
    fmt.Println(`用法:
  todo add <标题>     添加任务
  todo list           列出所有任务
  todo done <ID>      标记完成
  todo delete <ID>    删除任务`)
}
```

## 14.6 单元测试 task/task_test.go

```go
package task

import "testing"

func TestAdd(t *testing.T) {
    tl := &TaskList{NextID: 1}
    task := tl.Add("学习 Go")

    if task.ID != 1 {
        t.Errorf("期望 ID=1, 得到 %d", task.ID)
    }
    if len(tl.Tasks) != 1 {
        t.Errorf("期望 1 个任务, 得到 %d", len(tl.Tasks))
    }
}

func TestComplete(t *testing.T) {
    tl := &TaskList{NextID: 1}
    tl.Add("任务1")

    if err := tl.Complete(1); err != nil {
        t.Fatal(err)
    }
    if !tl.Tasks[0].Done {
        t.Error("任务应标记为完成")
    }

    if err := tl.Complete(999); err == nil {
        t.Error("完成不存在的任务应返回错误")
    }
}
```

## 14.7 运行项目

```bash
go build -o todo          # 编译
./todo add "学习 Go 语言"  # 添加任务
./todo add "写项目"
./todo list               # 查看
./todo done 1             # 完成任务1
./todo delete 2           # 删除任务2
go test ./...             # 运行测试
```

## 14.8 进阶练习

在此基础上尝试扩展：

1. **添加优先级**：给任务增加 high/medium/low 优先级并排序显示
2. **截止日期**：增加 due date 字段，列出即将到期的任务
3. **使用 flag 包**：用标准库 `flag` 或第三方 `cobra` 优化命令行解析
4. **彩色输出**：用 ANSI 转义码给不同状态上色
5. **并发处理**：批量导入任务时用 goroutine 加速

## 14.9 后续学习方向

- **Web 开发**：Gin、Echo 框架，构建 RESTful API
- **数据库**：`database/sql`、GORM、sqlx
- **微服务**：gRPC、Go-Micro、Kratos
- **云原生**：Docker、Kubernetes 客户端开发
- **中间件**：Redis、Kafka、消息队列客户端

## 结语

恭喜你完成了 Go 语言的系统学习！从环境搭建到项目实战，你已掌握 Go 的核心知识。编程能力靠实践积累，多写代码、多读优秀开源项目源码，持续精进。

推荐资源：
- 官方教程：https://go.dev/tour/
- 标准库文档：https://pkg.go.dev/std
- Go by Example：https://gobyexample.com/
- 《The Go Programming Language》（Go 圣经）

⬅️ 上一章：[13 - 测试与性能](../13-测试与性能/README.md)
🏠 返回首页：[总目录](../README.md)
