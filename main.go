package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"time"
)

const storageFileName = "tasks.json"

type Task struct {
	ID          int
	Description string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Tasks struct {
	LastId int
	Tasks []Task
}

func (t *Tasks) Add(description string) int {
	now := time.Now()
	t.Tasks = append(t.Tasks, Task{
		ID: t.LastId + 1,
		Description: description,
		Status: "todo",
		CreatedAt: now,
		UpdatedAt: now,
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

func main() {
	var tasks Tasks
	file, err := os.Open(storageFileName)

	if err != nil {
		if os.IsNotExist(err) {
			tasks = Tasks{}
		} else {
			fmt.Fprint(os.Stderr, err)
		}
	} else {
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		err = json.Unmarshal(data, &tasks)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	if len(os.Args) < 2{
		fmt.Fprintln(os.Stderr, "No command given")
		os.Exit(1)
	}

	
	switch command := os.Args[1]; command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Command `add` requires task description (string)")
			os.Exit(1)
		}

		description := os.Args[2]
		id := tasks.Add(description)
		fmt.Printf("Task added successfully (ID: %d)\n", id)
	
	case "update":
		if len(os.Args[2:]) < 2 {
			fmt.Fprintln(os.Stderr, "Command `update` requires task ID (int) and a new description")
			os.Exit(1)
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Couldn't parse ID (%v):\n%v\n", os.Args[2], err)
			os.Exit(1)
		}

		newDescription := os.Args[3]

		ok := tasks.Update(id, newDescription)
		if !ok {
			fmt.Fprintf(os.Stderr, "Couldn't update task with ID %d\n", id)
		}
	
	case "delete":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Command `delete` requires task ID (int)")
			os.Exit(1)
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Couldn't parse ID (%v):\n%v\n", os.Args[2], err)
			os.Exit(1)
		}

		tasks.Delete(id)
	
	case "mark-in-progress":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Command `delete` requires task ID (int)")
			os.Exit(1)
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Couldn't parse ID (%v):\n%v\n", os.Args[2], err)
			os.Exit(1)
		}

		ok := tasks.MarkInProgress(id)
		if !ok {
			fmt.Fprintf(os.Stderr, "Couldn't update task with ID %d\n", id)
		}
	}

	b, err := json.MarshalIndent(tasks, "", "\t")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	err = os.WriteFile(storageFileName, b, 0666)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}