package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Task struct {
	Name      string
	Completed bool
}

func addTask(tasks []Task, taskName string) []Task {
	return append(tasks, Task{Name: taskName, Completed: false})
}

func viewAllTasks(tasks []Task) {
	for _, task := range tasks {
		if task.Completed {
			fmt.Printf("[x] %s\n", task.Name)
		} else {
			fmt.Printf("[ ] %s\n", task.Name)
		}
	}
}

func completeTask(tasks *[]Task, index int) {
	(*tasks)[index].Completed = true
}

func removeTask(tasks []Task, index int) []Task {
	return append(tasks[:index], tasks[index+1:]...)
}

func printSummary(tasks []Task) {
	completed := 0
	for _, t := range tasks {
		if t.Completed {
			completed++
		}
	}
	fmt.Printf("Total: %d tasks (%d completed, %d remaining)\n",
		len(tasks), completed, len(tasks)-completed)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	header := strings.SplitN(scanner.Text(), ",", 2)
	appName := strings.TrimSpace(header[0])
	userName := ""
	if len(header) > 1 {
		userName = strings.TrimSpace(header[1])
	}

	scanner.Scan()
	tasksLine := scanner.Text()

	scanner.Scan()
	actionsLine := scanner.Text()

	// Build the starting list (empty line = empty list)
	tasks := []Task{}
	if strings.TrimSpace(tasksLine) != "" {
		for _, entry := range strings.Split(tasksLine, ",") {
			parts := strings.SplitN(entry, ":", 2)
			name := strings.TrimSpace(parts[0])
			done := len(parts) > 1 && strings.TrimSpace(parts[1]) == "true"
			tasks = append(tasks, Task{Name: name, Completed: done})
		}
	}

	// Welcome and menu
	fmt.Printf("Welcome to %s, %s!\n", appName, userName)
	fmt.Println("1. Add Task")
	fmt.Println("2. View Tasks")
	fmt.Println("3. Complete Task")
	fmt.Println("4. Remove Task")
	fmt.Println("5. Exit")
	fmt.Printf("Current tasks: %d\n", len(tasks))

	// Run the actions in order
	for _, action := range strings.Split(actionsLine, ",") {
		parts := strings.SplitN(strings.TrimSpace(action), "|", 2)
		command := parts[0]
		param := ""
		if len(parts) > 1 {
			param = parts[1]
		}

		switch command {
		case "add":
			fmt.Println("--- ADD TASK ---")
			tasks = addTask(tasks, param)
			fmt.Printf("Task '%s' added!\n", param)

		case "view":
			fmt.Println("--- VIEW TASKS ---")
			viewAllTasks(tasks)
			printSummary(tasks)

		case "complete":
			fmt.Println("--- COMPLETE TASK ---")
			index, err := strconv.Atoi(strings.TrimSpace(param))
			if err != nil || index < 0 || index >= len(tasks) {
				fmt.Println("Invalid task number")
			} else {
				name := tasks[index].Name
				completeTask(&tasks, index)
				fmt.Printf("Task '%s' marked as completed!\n", name)
			}

		case "remove":
			fmt.Println("--- REMOVE TASK ---")
			index, err := strconv.Atoi(strings.TrimSpace(param))
			if err != nil || index < 0 || index >= len(tasks) {
				fmt.Println("Invalid task number")
			} else {
				name := tasks[index].Name
				tasks = removeTask(tasks, index)
				fmt.Printf("Task '%s' removed successfully!\n", name)
			}

		case "exit":
			fmt.Println("--- EXIT ---")
			fmt.Println("Final list:")
			viewAllTasks(tasks)
			printSummary(tasks)
			fmt.Printf("Goodbye, %s!\n", userName)
			return
		}
	}
}
