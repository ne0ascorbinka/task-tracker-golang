package cmd

import (
	"fmt"
	"strconv"

	tasks "github.com/ne0ascorbinka/task-tracker-golang/internal"
	"github.com/spf13/cobra"
)

var markInProgressCmd = &cobra.Command{
	Use: "mark-in-progress <ID>",
	Short: "Mark task as in progress",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		tasks := cmd.Context().Value("tasks").(*tasks.Tasks)

		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task ID %q: must be a number", args[0])
		}

		ok := tasks.MarkInProgress(id)
		if !ok {
			return fmt.Errorf("Couldn't update task with ID %d\n", id)
		}

		return nil
	},
}

var markDoneCmd = &cobra.Command{
	Use: "mark-done <ID>",
	Short: "Mark task as done",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		tasks := cmd.Context().Value("tasks").(*tasks.Tasks)

		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task ID %q: must be a number", args[0])
		}

		ok := tasks.MarkDone(id)
		if !ok {
			return fmt.Errorf("Couldn't update task with ID %d\n", id)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(markInProgressCmd)
	rootCmd.AddCommand(markDoneCmd)
}