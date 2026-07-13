# 第 1 章 环境搭建与入门

## 1.1 Go 语言简介

Go（又称 Golang）是 Google 于 2009 年发布的开源编程语言，由 Rob Pike、Ken Thompson 等人设计。特点：

- **简洁**：语法精炼，关键字仅 25 个
- **高性能**：编译型语言，接近 C/C++ 的运行效率
- **并发友好**：原生 goroutine 与 channel 支持
- **自带 GC**：内存自动管理
- **跨平台**：一次编写，交叉编译到多平台

适用场景：云原生（Docker、Kubernetes 均用 Go 编写）、微服务、CLI 工具、网络服务器等。

## 1.2 安装 Go

### Windows 安装

1. 访问 https://go.dev/dl/ 下载 `.msi` 安装包
2. 双击安装，默认路径 `C:\Program Files\Go`
3. 安装程序会自动配置环境变量

### 验证安装

```bash
go version
# 输出示例：go version go1.21.5 windows/amd64
```

## 1.3 环境变量说明

| 变量 | 说明 |
| --- | --- |
| `GOROOT` | Go 安装目录（一般无需手动设置） |
| `GOPATH` | 工作区目录，默认 `%USERPROFILE%\go` |
| `GOPROXY` | 模块代理，国内建议设置加速 |
| `GOBIN` | 可执行文件安装目录 |

### 配置国内代理（推荐）

```bash
go env -w GOPROXY=https://goproxy.cn,direct
go env -w GO111MODULE=on
```

查看所有环境变量：

```bash
go env
```

## 1.4 第一个 Go 程序

创建文件 `hello.go`：

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go!")
}
```

运行：

```bash
go run hello.go       # 直接运行
go build hello.go     # 编译成可执行文件
```

### 代码解析

- `package main`：声明主包，程序入口所在包
- `import "fmt"`：导入格式化输入输出包
- `func main()`：主函数，程序执行起点
- `fmt.Println`：打印并换行

## 1.5 常用命令

| 命令 | 作用 |
| --- | --- |
| `go run` | 编译并运行 |
| `go build` | 编译生成可执行文件 |
| `go install` | 编译并安装到 GOBIN |
| `go fmt` | 格式化代码 |
| `go mod init` | 初始化模块 |
| `go get` | 下载依赖 |
| `go test` | 运行测试 |

## 1.6 开发工具推荐

- **VS Code** + Go 扩展（免费，轻量）
- **GoLand**（JetBrains，功能强大，付费）

## 本章小结

本章介绍了 Go 的特点、环境安装、环境变量配置与第一个程序。下一章进入基础语法。

➡️ 下一章：[02 - 基础语法](../02-基础语法/README.md)
