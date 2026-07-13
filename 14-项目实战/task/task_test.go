// task 包的单元测试。
//
// 运行方式（在 14-项目实战 目录下）：
//
//	go test ./...          // 运行所有包的测试
//	go test -v ./task      // 详细运行 task 包测试
package task

import "testing"

// TestAdd 测试添加任务
func TestAdd(t *testing.T) {
	tl := &TaskList{NextID: 1}
	task := tl.Add("学习 Go")

	if task.ID != 1 {
		t.Errorf("期望 ID=1, 得到 %d", task.ID)
	}
	if len(tl.Tasks) != 1 {
		t.Errorf("期望 1 个任务, 得到 %d", len(tl.Tasks))
	}
	if tl.NextID != 2 {
		t.Errorf("期望 NextID=2, 得到 %d", tl.NextID)
	}
}

// TestComplete 测试完成任务
func TestComplete(t *testing.T) {
	tl := &TaskList{NextID: 1}
	tl.Add("任务1")

	if err := tl.Complete(1); err != nil {
		t.Fatal(err) // Fatal 会立即终止本测试
	}
	if !tl.Tasks[0].Done {
		t.Error("任务应被标记为完成")
	}

	// 完成不存在的任务应返回错误
	if err := tl.Complete(999); err == nil {
		t.Error("完成不存在的任务应返回错误")
	}
}

// TestDelete 测试删除任务
func TestDelete(t *testing.T) {
	tl := &TaskList{NextID: 1}
	tl.Add("任务1")
	tl.Add("任务2")

	if err := tl.Delete(1); err != nil {
		t.Fatal(err)
	}
	if len(tl.Tasks) != 1 {
		t.Errorf("删除后期望剩 1 个任务, 得到 %d", len(tl.Tasks))
	}
	if tl.Tasks[0].ID != 2 {
		t.Errorf("期望剩下 ID=2 的任务, 得到 ID=%d", tl.Tasks[0].ID)
	}

	// 删除不存在的任务应返回错误
	if err := tl.Delete(999); err == nil {
		t.Error("删除不存在的任务应返回错误")
	}
}
