// utils 包：一个可被其它包导入的普通功能包。
//
// 规则：
//   - 同一目录下所有 .go 文件必须属于同一个包
//   - 包名一般与目录名相同（小写）
//   - 首字母大写的标识符（函数、变量、类型）才会被「导出」，可被外部访问
package utils

// Add 首字母大写 —— 导出函数，外部包可调用 utils.Add(...)
func Add(a, b int) int {
	return a + b
}

// Multiply 导出函数
func Multiply(a, b int) int {
	return multiply(a, b) // 调用包内私有函数
}

// multiply 首字母小写 —— 不导出，仅本包内部可用
func multiply(a, b int) int {
	return a * b
}

// Version 导出变量，外部可通过 utils.Version 访问
var Version = "1.0.0"
