# 第 10 章 包与模块

## 10.1 包（Package）

包是 Go 代码组织的基本单位。每个 `.go` 文件都属于一个包。

```go
package main    // 可执行程序的入口包
package utils   // 普通功能包
```

### 包的规则

- 同一目录下的所有文件必须属于同一个包
- `main` 包且含 `main()` 函数才能编译为可执行文件
- 包名一般与目录名相同（小写）

## 10.2 导入包

```go
import "fmt"                    // 单个导入

import (                        // 批量导入
    "fmt"
    "strings"
    "os"
)
```

### 导入别名

```go
import (
    "fmt"
    m "math/rand"          // 别名
    _ "database/sql"       // 空白导入，仅执行 init
    . "strings"            // 点导入，可省略包名前缀（不推荐）
)
```

## 10.3 可见性（导出规则）

Go 通过**首字母大小写**控制可见性：

```go
package mypackage

var PublicVar = "可被外部访问"    // 大写：导出（public）
var privateVar = "仅包内可见"     // 小写：不导出（private）

func PublicFunc() {}             // 导出
func privateFunc() {}            // 不导出
```

## 10.4 init 函数

每个包可以有 `init()` 函数，在包被导入时自动执行，先于 main：

```go
package main

func init() {
    fmt.Println("初始化配置")
}

func main() {
    fmt.Println("主函数")
}
// 输出顺序：初始化配置 → 主函数
```

## 10.5 Go Modules

Go Modules 是官方依赖管理方案（Go 1.11+）。

### 初始化模块

```bash
go mod init github.com/username/projectname
```

生成 `go.mod` 文件：

```
module github.com/username/projectname

go 1.21
```

### 添加依赖

```bash
go get github.com/gin-gonic/gin           # 最新版
go get github.com/gin-gonic/gin@v1.9.1    # 指定版本
```

### 常用 mod 命令

| 命令 | 作用 |
| --- | --- |
| `go mod init` | 初始化模块 |
| `go mod tidy` | 整理依赖，删除未用、补齐缺失 |
| `go mod download` | 下载依赖到本地缓存 |
| `go mod verify` | 校验依赖完整性 |
| `go mod graph` | 打印依赖图 |
| `go mod vendor` | 将依赖复制到 vendor 目录 |

## 10.6 go.mod 与 go.sum

- **go.mod**：记录模块路径、Go 版本、直接依赖
- **go.sum**：记录依赖的校验和，保证可重复构建

```
require (
    github.com/gin-gonic/gin v1.9.1
    github.com/stretchr/testify v1.8.4
)
```

## 10.7 项目目录结构（推荐）

```
myproject/
├── go.mod
├── go.sum
├── main.go               # 程序入口
├── cmd/                  # 多个可执行入口
│   └── server/
│       └── main.go
├── internal/            # 私有包，外部模块无法导入
│   └── service/
├── pkg/                 # 可被外部引用的公共库
│   └── util/
├── api/                 # API 定义
├── configs/             # 配置文件
└── test/                # 额外的测试
```

> `internal/` 目录是 Go 的特殊约定：其中的包只能被父目录及子目录导入。

## 10.8 使用本地包示例

```go
// 文件：myproject/utils/math.go
package utils

func Add(a, b int) int {
    return a + b
}
```

```go
// 文件：myproject/main.go
package main

import (
    "fmt"
    "github.com/username/myproject/utils"
)

func main() {
    fmt.Println(utils.Add(1, 2))
}
```

## 本章小结

掌握了包组织、可见性、Go Modules 依赖管理与项目结构。进阶篇结束，进入实战篇。

⬅️ 上一章：[09 - 并发编程](../09-并发编程/README.md)
➡️ 下一章：[11 - 常用标准库](../11-常用标准库/README.md)
