package cmd

import (
	"fmt"
	"strconv"

	tasks "github.com/ne0ascorbinka/task-tracker-golang/internal"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use: "update <ID> <description>",
	Short: "Update the task description",
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		tasks := cmd.Context().Value("tasks").(*tasks.Tasks)

		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task ID %q: must be a number", args[0])
		}

		newDescription := args[1]

		ok := tasks.Update(id, newDescription)
		if !ok {
			return fmt.Errorf("Couldn't update task with ID %d\n", id)
		}

		fmt.Printf("Task %d updated successfully!\n", id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)
}