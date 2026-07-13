// 第 8 章：错误处理 —— 代码演示
//
// 运行方式：go run main.go
//
// 本文件演示：errors.New、fmt.Errorf、自定义错误类型、
// 错误包装 %w、errors.Is / errors.As、哨兵错误、panic/recover。
package main

import (
	"errors"
	"fmt"
	"strconv"
)

// ==================== 8.6 哨兵错误 ====================

// 预定义的错误变量，供调用方用 errors.Is 比较
var ErrNotFound = errors.New("未找到")

// ==================== 8.4 自定义错误类型 ====================

// ValidationError 自定义错误类型，携带额外字段
type ValidationError struct {
	Field string
	Msg   string
}

// 实现 error 接口的 Error() string 方法
func (e *ValidationError) Error() string {
	return fmt.Sprintf("字段 %s 验证失败: %s", e.Field, e.Msg)
}

// ==================== 8.3 创建错误 ====================

// check 用 errors.New 返回简单错误
func check(age int) error {
	if age < 0 {
		return errors.New("年龄不能为负数")
	}
	return nil
}

// divide 用 fmt.Errorf 返回带格式化信息的错误
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("除数为零: a=%d", a)
	}
	return a / b, nil
}

// validate 返回自定义错误类型
func validate(name string) error {
	if name == "" {
		return &ValidationError{Field: "name", Msg: "不能为空"}
	}
	return nil
}

// findUser 模拟查找失败，返回哨兵错误
func findUser(id int) error {
	if id != 1 {
		return ErrNotFound
	}
	return nil
}

// ==================== 8.5 错误包装 ====================

// processUser 用 %w 包装底层错误，保留错误链并添加上下文
func processUser(id int) error {
	if err := findUser(id); err != nil {
		return fmt.Errorf("处理用户 %d 失败: %w", id, err)
	}
	return nil
}

// ==================== 8.8 panic / recover ====================

// safeRun 在边界处用 recover 捕获 panic
func safeRun() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("  捕获 panic:", r)
		}
	}()
	_, err := strconv.Atoi("abc") // 会返回错误
	if err != nil {
		panic(fmt.Sprintf("无法解析字符串为数字: %v", err))
	}
}

func main() {
	// ==================== 8.1/8.3 基本错误处理 ====================
	fmt.Println("===== 8.3 创建错误 =====")
	if err := check(-5); err != nil {
		fmt.Println("check 出错:", err)
	}
	if _, err := divide(10, 0); err != nil {
		fmt.Println("divide 出错:", err)
	}

	// ==================== 8.4 自定义错误类型 ====================
	fmt.Println("\n===== 8.4 自定义错误类型 =====")
	if err := validate(""); err != nil {
		fmt.Println("validate 出错:", err)
	}

	// ==================== 8.5 错误包装 + errors.Is ====================
	fmt.Println("\n===== 8.5 错误包装 & errors.Is =====")
	err := processUser(999)
	fmt.Println("完整错误:", err)
	// errors.Is 会沿错误链查找，判断是否包含 ErrNotFound
	if errors.Is(err, ErrNotFound) {
		fmt.Println("判断结果: 错误链中包含 ErrNotFound（资源不存在）")
	}

	// ==================== errors.As：提取特定类型 ====================
	fmt.Println("\n===== errors.As 提取错误类型 =====")
	wrapped := fmt.Errorf("外层上下文: %w", validate(""))
	var valErr *ValidationError
	// errors.As 从错误链中提取 *ValidationError 类型
	if errors.As(wrapped, &valErr) {
		fmt.Println("提取到验证错误，字段:", valErr.Field, "原因:", valErr.Msg)
	}

	// ==================== 8.8 panic / recover ====================
	fmt.Println("\n===== 8.8 panic / recover =====")
	safeRun()
	fmt.Println("safeRun 之后程序继续运行，没有崩溃")
}
