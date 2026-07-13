// 第 3 章：流程控制 —— 代码演示
//
// 运行方式：go run main.go
//
// 本文件演示：if 条件、for 循环、switch、break/continue、
// 标签跳转、goto、defer 延迟执行。
package main

import "fmt"

// doSomething 模拟一个可能出错的操作，用于演示带初始化语句的 if
func doSomething(fail bool) error {
	if fail {
		return fmt.Errorf("操作失败了")
	}
	return nil
}

func main() {
	// ==================== 3.1 if 条件语句 ====================
	fmt.Println("===== 3.1 if 条件 =====")
	score := 75
	if score >= 60 {
		fmt.Println("及格")
	} else if score >= 40 {
		fmt.Println("补考")
	} else {
		fmt.Println("不及格")
	}

	// 带初始化语句的 if：err 的作用域仅限于 if-else 块内
	if err := doSomething(false); err != nil {
		fmt.Println("出错:", err)
	} else {
		fmt.Println("操作成功")
	}

	// ==================== 3.2 for 循环 ====================
	fmt.Println("\n===== 3.2 for 循环 =====")

	// 标准三段式：初始化; 条件; 递增
	fmt.Print("三段式: ")
	for i := 0; i < 5; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// 类 while 用法：只保留条件
	fmt.Print("类 while: ")
	n := 0
	for n < 5 {
		fmt.Print(n, " ")
		n++
	}
	fmt.Println()

	// 无限循环 + break 退出
	fmt.Print("无限循环+break: ")
	count := 0
	for {
		if count == 3 {
			break // 满足条件时跳出
		}
		fmt.Print(count, " ")
		count++
	}
	fmt.Println()

	// range 遍历切片：同时得到索引和值
	fmt.Println("range 遍历:")
	nums := []int{10, 20, 30}
	for index, value := range nums {
		fmt.Printf("  索引 %d = 值 %d\n", index, value)
	}

	// ==================== 3.3 switch 语句 ====================
	fmt.Println("\n===== 3.3 switch =====")
	day := "Sat"
	switch day {
	case "Mon", "Tue", "Wed", "Thu", "Fri": // 一个 case 可匹配多个值
		fmt.Println("工作日")
	case "Sat", "Sun":
		fmt.Println("周末")
	default:
		fmt.Println("未知")
	}

	// fallthrough：强制贯穿到下一个 case（Go 默认不贯穿）
	fmt.Print("fallthrough 演示: ")
	switch num := 1; num {
	case 1:
		fmt.Print("one ")
		fallthrough // 继续执行下一个 case，不再判断条件
	case 2:
		fmt.Print("two ")
	case 3:
		fmt.Print("three ")
	}
	fmt.Println()

	// 无表达式 switch：可替代冗长的 if-else 链
	grade := 85
	switch {
	case grade >= 90:
		fmt.Println("优秀")
	case grade >= 60:
		fmt.Println("及格")
	default:
		fmt.Println("不及格")
	}

	// ==================== 3.4 跳转语句 ====================
	fmt.Println("\n===== 3.4 break / continue =====")
	fmt.Print("跳过偶数，遇 5 停止: ")
	for i := 0; i < 10; i++ {
		if i == 5 {
			break // 跳出整个循环
		}
		if i%2 == 0 {
			continue // 跳过本次迭代，进入下一次
		}
		fmt.Print(i, " ")
	}
	fmt.Println()

	// 标签跳转：break/continue 可指定跳出哪一层循环
	fmt.Println("标签跳转 break outer:")
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j == 2 {
				break outer // 直接跳出外层循环
			}
			fmt.Printf("  i=%d j=%d\n", i, j)
		}
	}

	// goto（谨慎使用，一般用循环替代）
	fmt.Print("goto 演示: ")
	i := 0
loop:
	if i < 5 {
		fmt.Print(i, " ")
		i++
		goto loop
	}
	fmt.Println()

	// ==================== 3.5 defer 延迟执行 ====================
	fmt.Println("\n===== 3.5 defer（后进先出）=====")
	// defer 会在函数返回前执行，多个 defer 按 LIFO 顺序执行
	defer fmt.Println("defer 1（最先注册，最后执行）")
	defer fmt.Println("defer 2")
	defer fmt.Println("defer 3（最后注册，最先执行）")
	fmt.Println("main 函数体最后一行（正常执行）")
	// 程序在此结束前，会依次打印 defer 3、defer 2、defer 1
}
