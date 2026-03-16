package tasks

import (
	"fmt"
	"slices"
	"time"
)

type Task struct {
	ID          int
	Description string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (t Task) String() string {
	s := fmt.Sprintf(`'%s':
    ID: %d
    status: %s
    created at: %v`, t.Description, t.ID, t.Status, t.CreatedAt)
	if t.UpdatedAt != t.CreatedAt {
		s += fmt.Sprintf("\n    updated at :%v\n", t.UpdatedAt)
	}
	return s
}

type Tasks struct {
	LastId int
	Tasks  []Task
}

func (t *Tasks) Add(description string) int {
	now := time.Now()
	t.Tasks = append(t.Tasks, Task{
		ID:          t.LastId + 1,
		Description: description,
		Status:      "todo",
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	t.LastId++
	return t.LastId
}

func (t *Tasks) Update(id int, newDescription string) bool {
	i := slices.IndexFunc(t.Tasks, func(t Task) bool {
		return t.ID == id
	})

	if i == -1 {
		return false
	}

	t.Tasks[i].Description = newDescription
	t.Tasks[i].UpdatedAt = time.Now()
	return true
}

func (t *Tasks) Delete(id int) {
	t.Tasks = slices.DeleteFunc(t.Tasks, func(t Task) bool {
		return t.ID == id
	})
}

func (t *Tasks) MarkInProgress(id int) bool {
	i := slices.IndexFunc(t.Tasks, func(t Task) bool {
		return t.ID == id
	})

	if i == -1 {
		return false
	}

	t.Tasks[i].Status = "in-progress"
	return true
}

func (t *Tasks) MarkDone(id int) bool {
	i := slices.IndexFunc(t.Tasks, func(t Task) bool {
		return t.ID == id
	})

	if i == -1 {
		return false
	}

	t.Tasks[i].Status = "done"
	return true
}