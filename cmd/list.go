package cmd

import (
	"fmt"
	"slices"
	"strings"

	tasks "github.com/ne0ascorbinka/task-tracker-golang/internal"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use: "list [filter]",
	Short: "List tasks. Filter possible",
	Annotations: map[string]string{
		"type": "read-only",
	},
	Args: cobra.RangeArgs(0, 1),
	Run: func(cmd *cobra.Command, args []string) {
		taskList := cmd.Context().Value("tasks").(*tasks.Tasks)
		filteredTasks := slices.Clone(taskList.Tasks)
		if len(args) == 0 {
			if len(taskList.Tasks) == 0 {
				fmt.Println("No tasks yet")
				return
			}			
		} else {
			status := args[0]
			filteredTasks = slices.DeleteFunc(filteredTasks, func(t tasks.Task) bool {
				return t.Status != status
			})
		}

		if len(filteredTasks) == 0 {
			fmt.Println("No such tasks")
			return
		}

		lines := make([]string, len(filteredTasks))
		for i, v := range filteredTasks {
			lines[i] = v.String()
		}
		fmt.Println(strings.Join(lines, "\n\n"))
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}