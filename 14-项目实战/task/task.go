// task 包：待办事项的数据模型与业务逻辑（增删改查）。
//
// 本包不关心数据从哪来、存到哪去，只负责纯粹的内存操作，
// 便于单独进行单元测试（见 task_test.go）。
package task

import (
	"errors"
	"time"
)

// ErrTaskNotFound 哨兵错误：任务不存在
var ErrTaskNotFound = errors.New("任务不存在")

// Task 表示一条待办任务
type Task struct {
	ID        int       `json:"id"`         // 任务编号
	Title     string    `json:"title"`      // 标题
	Done      bool      `json:"done"`       // 是否完成
	CreatedAt time.Time `json:"created_at"` // 创建时间
}

// TaskList 任务集合，含自增 ID 计数器
type TaskList struct {
	Tasks  []Task `json:"tasks"`
	NextID int    `json:"next_id"`
}

// Add 添加一条任务，返回新建的任务
func (tl *TaskList) Add(title string) Task {
	t := Task{
		ID:        tl.NextID,
		Title:     title,
		Done:      false,
		CreatedAt: time.Now(),
	}
	tl.Tasks = append(tl.Tasks, t)
	tl.NextID++ // ID 自增，保证唯一
	return t
}

// Complete 根据 ID 标记任务为已完成
func (tl *TaskList) Complete(id int) error {
	for i := range tl.Tasks {
		if tl.Tasks[i].ID == id {
			tl.Tasks[i].Done = true
			return nil
		}
	}
	return ErrTaskNotFound
}

// Delete 根据 ID 删除任务
func (tl *TaskList) Delete(id int) error {
	for i := range tl.Tasks {
		if tl.Tasks[i].ID == id {
			// 用切片拼接删除索引 i 处的元素
			tl.Tasks = append(tl.Tasks[:i], tl.Tasks[i+1:]...)
			return nil
		}
	}
	return ErrTaskNotFound
}
