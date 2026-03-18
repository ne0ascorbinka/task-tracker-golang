package cmd

import (
	"context"
	"os"

	tasks "github.com/ne0ascorbinka/task-tracker-golang/internal"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use: "task-tracker",
	Short: "A simple CLI to manage your tasks",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		t, err := tasks.LoadTasks()
		if err != nil {
			return err
		}

		ctx := context.WithValue(cmd.Context(), "tasks", t)
		cmd.SetContext(ctx)

		return nil
	},
	PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Annotations["type"] != "read-only" {
			t := cmd.Context().Value("tasks").(*tasks.Tasks)
			return t.Save()
		}

		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}