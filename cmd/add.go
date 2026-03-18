package cmd

import (
	"fmt"

	tasks "github.com/ne0ascorbinka/task-tracker-golang/internal"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use: "add <description>",
	Short: "Add a new task",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		tasks := cmd.Context().Value("tasks").(*tasks.Tasks)
		description := args[0]
		id := tasks.Add(description)
		fmt.Printf("Task added successfully (ID: %d)\n", id)
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}