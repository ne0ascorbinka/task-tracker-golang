package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"

	tasks "github.com/ne0ascorbinka/task-tracker-golang/internal"
)

func main() {
	taskList, err := tasks.LoadTasks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error occured while loading tasks:\n%s\n", err)
		os.Exit(1)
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
		id := taskList.Add(description)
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

		ok := taskList.Update(id, newDescription)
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

		taskList.Delete(id)
	
	case "mark-in-progress":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Command `mark-in-progress` requires task ID (int)")
			os.Exit(1)
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Couldn't parse ID (%v):\n%v\n", os.Args[2], err)
			os.Exit(1)
		}

		ok := taskList.MarkInProgress(id)
		if !ok {
			fmt.Fprintf(os.Stderr, "Couldn't update task with ID %d\n", id)
		}
	
	case "mark-done":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Command `mark-done` requires task ID (int)")
			os.Exit(1)
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Couldn't parse ID (%v):\n%v\n", os.Args[2], err)
			os.Exit(1)
		}

		ok := taskList.MarkDone(id)
		if !ok {
			fmt.Fprintf(os.Stderr, "Couldn't update task with ID %d\n", id)
		}

	case "list":
		filteredTasks := slices.Clone(taskList.Tasks)
		if len(os.Args) == 2 {
			if len(taskList.Tasks) == 0 {
				fmt.Println("No tasks yet")
				break
			}			
		} else {
			status := os.Args[2]
			filteredTasks = slices.DeleteFunc(filteredTasks, func(t tasks.Task) bool {
				return t.Status != status
			})
		}

		if len(filteredTasks) == 0 {
			fmt.Println("No such tasks")
			break
		}

		lines := make([]string, len(filteredTasks))
		for i, v := range filteredTasks {
			lines[i] = v.String()
		}
		fmt.Println(strings.Join(lines, "\n\n"))
	}

	err = taskList.Save()
	if err != nil {
		log.Fatal(err)
	}
}