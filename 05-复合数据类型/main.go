// 第 5 章：复合数据类型 —— 代码演示
//
// 运行方式：go run main.go
//
// 本文件演示：数组、切片（append/切片操作/copy）、映射 map、
// 指针、值类型 vs 引用类型。
package main

import "fmt"

// modifySlice 演示切片是引用类型：修改会影响原切片
func modifySlice(s []int) {
	s[0] = 100 // 通过共享的底层数组修改，调用方能看到变化
}

// modifyArray 演示数组是值类型：传参会复制，修改不影响原数组
func modifyArray(a [3]int) {
	a[0] = 100 // 只修改了副本
}

func main() {
	// ==================== 5.1 数组 ====================
	fmt.Println("===== 5.1 数组（固定长度，值类型）=====")
	var arr [5]int             // 长度 5 的零值数组 [0 0 0 0 0]
	arr2 := [3]int{1, 2, 3}    // 初始化
	arr3 := [...]int{1, 2, 3, 4} // ... 自动推断长度为 4
	arr4 := [5]int{0: 10, 4: 50} // 指定索引赋值，其余为 0
	fmt.Println("零值数组:", arr)
	fmt.Println("初始化:", arr2, "长度:", len(arr2))
	fmt.Println("自动长度:", arr3)
	fmt.Println("指定索引:", arr4)

	// ==================== 5.2 切片 ====================
	fmt.Println("\n===== 5.2 切片（可变长度，引用类型）=====")
	s := []int{1, 2, 3}     // 字面量创建
	s2 := make([]int, 3)    // 长度 3，容量 3
	s3 := make([]int, 3, 10) // 长度 3，容量 10
	fmt.Printf("字面量: %v\n", s)
	fmt.Printf("make(3): %v, len=%d cap=%d\n", s2, len(s2), cap(s2))
	fmt.Printf("make(3,10): %v, len=%d cap=%d\n", s3, len(s3), cap(s3))

	// append 追加元素（返回新切片，需重新赋值）
	s = append(s, 4)       // 追加一个
	s = append(s, 5, 6, 7) // 追加多个
	other := []int{8, 9}
	s = append(s, other...) // 追加另一个切片（展开）
	fmt.Println("append 后:", s)

	// 切片操作 s[low:high]，区间为 [low, high)
	fmt.Println("s[1:3] =", s[1:3]) // 索引 1、2
	fmt.Println("s[:2]  =", s[:2])  // 前两个
	fmt.Println("s[2:]  =", s[2:])  // 从索引 2 到末尾

	// copy 深拷贝，避免共享底层数组
	src := []int{1, 2, 3}
	dst := make([]int, len(src))
	copy(dst, src)
	dst[0] = 999
	fmt.Printf("copy 后 src=%v（未受影响）, dst=%v\n", src, dst)

	// ==================== 5.3 映射 map ====================
	fmt.Println("\n===== 5.3 映射 map（键值对，无序）=====")
	m := map[string]int{
		"apple":  5,
		"banana": 3,
	}
	m["cherry"] = 8 // 添加
	m["apple"] = 6  // 修改
	delete(m, "banana") // 删除
	fmt.Println("map:", m)

	// 判断键是否存在：value, ok := m[key]
	if value, ok := m["apple"]; ok {
		fmt.Println("apple 存在，数量:", value)
	}
	if _, ok := m["banana"]; !ok {
		fmt.Println("banana 已被删除")
	}

	// 遍历 map（注意：每次遍历顺序是随机的）
	fmt.Println("遍历 map:")
	for key, value := range m {
		fmt.Printf("  %s = %d\n", key, value)
	}

	// ==================== 5.4 指针 ====================
	fmt.Println("\n===== 5.4 指针 =====")
	x := 10
	p := &x // & 取地址，p 是指向 x 的指针
	fmt.Printf("x=%d, &x=%p, *p=%d\n", x, p, *p) // *p 解引用得到值
	*p = 20 // 通过指针修改 x
	fmt.Println("通过指针修改后 x =", x)

	np := new(int) // new 分配一个零值 int 并返回其指针
	*np = 100
	fmt.Println("new(int) 指向的值 =", *np)

	// ==================== 5.5 值类型 vs 引用类型 ====================
	fmt.Println("\n===== 5.5 值类型 vs 引用类型 =====")
	sliceData := []int{1, 2, 3}
	modifySlice(sliceData) // 切片是引用类型，会被修改
	fmt.Println("切片传参后:", sliceData, "（第一个元素被改为 100）")

	arrData := [3]int{1, 2, 3}
	modifyArray(arrData) // 数组是值类型，不会被修改
	fmt.Println("数组传参后:", arrData, "（未变，因为传的是副本）")
}
