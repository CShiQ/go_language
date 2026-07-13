// storage 包：负责任务数据的持久化（读写 JSON 文件）。
//
// 把「存储」与「业务逻辑(task)」分离，是良好的分层设计，
// 将来若要换成数据库存储，只需替换本包即可。
package storage

import (
	"encoding/json"
	"os"

	"todo/task" // 导入本模块的 task 包
)

// fileName 数据文件名，保存在程序运行目录下
const fileName = "tasks.json"

// Save 将任务列表序列化为 JSON 并写入文件
func Save(tl *task.TaskList) error {
	data, err := json.MarshalIndent(tl, "", "  ") // 带缩进，便于人工查看
	if err != nil {
		return err
	}
	return os.WriteFile(fileName, data, 0644)
}

// Load 从文件读取任务列表；文件不存在时返回一个空列表
func Load() (*task.TaskList, error) {
	tl := &task.TaskList{NextID: 1} // 默认空列表，ID 从 1 开始

	data, err := os.ReadFile(fileName)
	if os.IsNotExist(err) {
		return tl, nil // 首次运行文件不存在，属于正常情况
	}
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(data, tl); err != nil {
		return nil, err
	}
	return tl, nil
}
