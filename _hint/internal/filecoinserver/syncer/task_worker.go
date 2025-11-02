package syncer

import "github.com/KimDaeikk/fm-go-rpc/types"

func fetchPendingTasks() ([]Task, error) {
	rows, err := types.DB.Query("SELECT id, status, details FROM transaction_tasks WHERE status = 'pending' LIMIT ?", taskFetchLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var task Task
		if err := rows.Scan(&task.ID, &task.Status, &task.Details); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}
