package internal

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Xebec19/cli-task-manager/internal/models"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	TaskFile    string
	Priority    string
	ShowAll     bool
	TaskManager *models.TaskManager
)

func LoadTasks(cmd *cobra.Command, args []string) {
	file := getTaskFile()
	TaskManager = &models.TaskManager{
		Tasks:    make([]models.Task, 0),
		NextID:   1,
		FilePath: file,
	}

	if data, err := os.ReadFile(file); err == nil {
		json.Unmarshal(data, TaskManager)
	}
}

func getTaskFile() string {
	if TaskFile != "" {
		return TaskFile
	}
	return viper.GetString("file")
}

func SaveTasks(cmd *cobra.Command, args []string) {
	data, err := json.MarshalIndent(TaskManager, "", "  ")
	if err != nil {
		fmt.Printf("Error saving tasks: %v\n", err)
		return
	}

	os.WriteFile(TaskManager.FilePath, data, 0644)
}

func AddTask(cmd *cobra.Command, args []string) {
	description := strings.Join(args, " ")

	// Validate priority
	validPriorities := map[string]bool{"high": true, "medium": true, "low": true}
	if !validPriorities[Priority] {
		fmt.Printf("Invalid priority '%s'. Use: high, medium, or low\n", Priority)
		os.Exit(1)
	}

	task := models.Task{
		ID:          TaskManager.NextID,
		Description: description,
		Priority:    Priority,
		Completed:   false,
		CreatedAt:   time.Now(),
	}

	TaskManager.Tasks = append(TaskManager.Tasks, task)
	TaskManager.NextID++

	fmt.Printf("Added task #%d: %s [%s]\n", task.ID, task.Description, task.Priority)
}

func ListTasks(cmd *cobra.Command, args []string) {
	if len(TaskManager.Tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	fmt.Printf("%-4s %-10s %-50s %-10s %s\n", "ID", "STATUS", "DESCRIPTION", "PRIORITY", "CREATED")
	fmt.Println(strings.Repeat("-", 90))

	for _, task := range TaskManager.Tasks {
		if !ShowAll && task.Completed {
			continue
		}

		status := "PENDING"
		if task.Completed {
			status = "DONE"
		}

		fmt.Printf("%-4d %-10s %-50s %-10s %s\n",
			task.ID,
			status,
			truncate(task.Description, 50),
			strings.ToUpper(task.Priority),
			task.CreatedAt.Format("2006-01-02"))
	}
}

func CompleteTask(cmd *cobra.Command, args []string) {
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Printf("Invalid task ID: %s\n", args[0])
		os.Exit(1)
	}

	for i := range TaskManager.Tasks {
		if TaskManager.Tasks[i].ID == id {
			if TaskManager.Tasks[i].Completed {
				fmt.Printf("Task #%d is already completed\n", id)
				return
			}

			now := time.Now()
			TaskManager.Tasks[i].Completed = true
			TaskManager.Tasks[i].CompletedAt = &now

			fmt.Printf("Completed task #%d: %s\n", id, TaskManager.Tasks[i].Description)
			return
		}
	}

	fmt.Printf("Task #%d not found\n", id)
	os.Exit(1)
}

func DeleteTask(cmd *cobra.Command, args []string) {
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Printf("Invalid task ID: %s\n", args[0])
		os.Exit(1)
	}

	for i, task := range TaskManager.Tasks {
		if task.ID == id {
			// Remove task from slice
			TaskManager.Tasks = append(TaskManager.Tasks[:i], TaskManager.Tasks[i+1:]...)
			fmt.Printf("Deleted task #%d: %s\n", id, task.Description)
			return
		}
	}

	fmt.Printf("Task #%d not found\n", id)
	os.Exit(1)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
