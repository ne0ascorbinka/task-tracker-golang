package cmd

import (
	"fmt"
	"strconv"

	tasks "github.com/ne0ascorbinka/task-tracker-golang/internal"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use: "delete <ID>",
	Short: "Delete the task",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		tasks := cmd.Context().Value("tasks").(*tasks.Tasks)

		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task ID %q: must be a number", args[0])
		}

		tasks.Delete(id)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}