// 第 10 章：包与模块 —— 代码演示
//
// 本示例是一个完整的 Go Module，目录结构如下：
//
//	10-包与模块/
//	├── go.mod            // module ch10demo
//	├── main.go           // 本文件，package main
//	└── utils/
//	    └── math.go       // package utils，被 main 导入
//
// 运行方式（在 10-包与模块 目录下执行）：
//
//	go run .           // 运行整个 main 包
//	go build           // 编译
//	go mod tidy        // 整理依赖（本例无第三方依赖）
package main

import (
	"fmt"

	// 导入本模块下的 utils 包。
	// 导入路径 = 模块名(ch10demo) + 子目录(/utils)
	"ch10demo/utils"
)

// ==================== 10.4 init 函数 ====================

// init 在包被加载时自动执行，且先于 main 函数
func init() {
	fmt.Println("[init] 包初始化：先于 main 执行")
}

func main() {
	fmt.Println("[main] 主函数开始执行")

	// ==================== 10.2/10.3 使用导入的包 ====================
	fmt.Println("\n===== 调用 utils 包的导出函数 =====")
	fmt.Println("utils.Add(3, 4)      =", utils.Add(3, 4))
	fmt.Println("utils.Multiply(3, 4) =", utils.Multiply(3, 4))

	// ==================== 10.3 可见性（导出规则）====================
	fmt.Println("\n===== 访问导出变量 =====")
	fmt.Println("utils.Version =", utils.Version)
	// 注意：utils.multiply（小写）无法在这里访问，因为它未被导出。
	// 取消下面这行注释会导致编译错误：
	// fmt.Println(utils.multiply(2, 3)) // 编译错误：cannot refer to unexported name

	fmt.Println("\n本章要点：")
	fmt.Println("- 首字母大写=导出(public)，小写=私有(private)")
	fmt.Println("- 导入路径 = 模块名 + 子目录路径")
	fmt.Println("- init() 在 main() 之前自动执行")
	fmt.Println("- go mod init <模块名> 初始化模块，生成 go.mod")
}
