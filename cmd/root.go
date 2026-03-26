/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"

	"github.com/Xebec19/cli-task-manager/internal"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "cli-task-manager",
	Short: "A brief description of your application",
	Long: `A longer description that spans multiple lines and likely contains
examples and usage of using your application. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
	PersistentPreRun:  internal.LoadTasks,
	PersistentPostRun: internal.SaveTasks,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.cli-task-manager.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")

	// Persistent flags available to all commands
	rootCmd.PersistentFlags().StringVar(&internal.TaskFile, "file", "", "task file (default is $HOME/.taskman.json)")

	// Local flags for specific commands
	addCmd.Flags().StringVarP(&internal.Priority, "priority", "p", "medium", "task priority (high, medium, low)")
	listCmd.Flags().BoolVarP(&internal.ShowAll, "all", "a", false, "show completed tasks too")

	// Add subcommands
	rootCmd.AddCommand(addCmd, listCmd, completeCmd, deleteCmd)

	// Setup configuration
	internal.SetupConfig()

}
