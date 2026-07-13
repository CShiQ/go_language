# Go 语言学习文档

一套系统化、循序渐进的 Go 语言学习资料。按章节拆分目录，每章都配有**可直接运行的代码演示**，边学边练。

## 目录导航

每个章节目录包含：`README.md`（知识讲解）+ `go.mod` + `main.go`（带详细中文注释的可运行示例）。

### 基础篇
- [01 - 环境搭建与入门](./01-环境搭建与入门/README.md) — Hello World、运行环境信息
- [02 - 基础语法](./02-基础语法/README.md) — 变量、常量、类型、字符串、格式化
- [03 - 流程控制](./03-流程控制/README.md) — if / for / switch / defer / 跳转
- [04 - 函数](./04-函数/README.md) — 多返回值、闭包、递归、panic/recover
- [05 - 复合数据类型](./05-复合数据类型/README.md) — 数组、切片、map、指针

### 进阶篇
- [06 - 结构体与方法](./06-结构体与方法/README.md) — 方法、组合、标签、JSON
- [07 - 接口](./07-接口/README.md) — 隐式实现、多态、类型断言、Stringer
- [08 - 错误处理](./08-错误处理/README.md) — error、包装 %w、errors.Is/As
- [09 - 并发编程](./09-并发编程/README.md) — goroutine、channel、select、sync、context
- [10 - 包与模块](./10-包与模块/README.md) — 多包结构、可见性、Go Modules

### 实战篇
- [11 - 常用标准库](./11-常用标准库/README.md) — strings/strconv/math/time/json/sort/regexp
- [12 - 文件与 IO](./12-文件与IO/README.md) — 文件读写、bufio、io.Copy、目录遍历
- [13 - 测试与性能](./13-测试与性能/README.md) — 单元/表驱动/基准/示例测试
- [14 - 项目实战](./14-项目实战/README.md) — 完整 Todo CLI（多包 + 测试 + JSON 持久化）

## 快速开始

### 环境要求

- 已安装 Go 1.21+（本仓库示例在 Go 1.26 下验证通过）
- 建议配置国内模块代理加速（所有示例仅用标准库，无需下载第三方依赖）：

```bash
go env -w GOPROXY=https://goproxy.cn,direct
```

### 运行章节示例

每个章节是一个独立的 Go module，进入对应目录即可运行：

```bash
cd 01-环境搭建与入门
go run .              # 编译并运行本章演示
```

各章节常用命令：

```bash
# 第 13 章：运行测试、基准测试、覆盖率
cd 13-测试与性能
go run .
go test -v ./mathutil
go test -bench=. -benchmem ./mathutil
go test -cover ./mathutil

# 第 14 章：编译并使用 Todo CLI
cd 14-项目实战
go test ./...                     # 运行单元测试
go run . add "学习 Go 语言"        # 添加任务
go run . list                     # 列出任务
go run . done 1                   # 标记完成
go run . delete 2                 # 删除任务
```

## 代码演示一览

| 章节 | 结构 | 演示要点 |
| --- | --- | --- |
| 01 环境搭建 | `main.go` | Hello World、打印 Go 版本 / 系统 / 架构 |
| 02 基础语法 | `main.go` | 变量、常量与 iota、零值、字符串、类型转换、运算符 |
| 03 流程控制 | `main.go` | if / for / switch / fallthrough、标签跳转、goto、defer |
| 04 函数 | `main.go` | 多返回值、命名返回、可变参数、闭包、递归、panic/recover |
| 05 复合类型 | `main.go` | 数组、切片、map、指针、值/引用传递对比 |
| 06 结构体 | `main.go` | 方法、值/指针接收者、组合、JSON 标签、匿名结构体 |
| 07 接口 | `main.go` | 隐式实现、多态、any、类型断言、类型 switch、Stringer |
| 08 错误处理 | `main.go` | errors.New/Errorf、自定义错误、%w 包装、Is/As、哨兵错误 |
| 09 并发编程 | `main.go` | goroutine、channel、select、WaitGroup/Mutex/Once、context、Worker Pool |
| 10 包与模块 | `main.go` + `utils/` | 多包结构、导出规则、init 函数 |
| 11 标准库 | `main.go` | strings/strconv/math/time/json/os/sort/regexp |
| 12 文件与 IO | `main.go` | 文件读写、bufio、追加、io.Copy、目录遍历（用临时目录，自动清理） |
| 13 测试与性能 | `main.go` + `mathutil/` | 单元 / 表驱动 / 基准 / 示例测试（`_test.go`） |
| 14 项目实战 | `main.go` + `task/` + `storage/` | 完整 Todo CLI，含单元测试与 JSON 持久化 |

## 学习建议

1. **按顺序学习**：从基础篇开始，打好语法基础再进入进阶篇。
2. **动手实践**：每章都有可运行的 `main.go`，先跑一遍看输出，再改代码验证理解。
3. **善用官方文档**：https://go.dev/doc/ 与 https://pkg.go.dev/
4. **多写项目**：学到进阶篇后，边学边做小项目巩固（第 14 章的 Todo CLI 是很好的起点）。

## 版本说明

- 文档基于 Go 1.21+ 编写，代码示例在 Go 1.26 下验证通过
- 全部 14 章示例均可 `go build` / `go vet` / `go run` 成功运行
- 编写日期：2026-07-13
