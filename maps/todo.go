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

func addTask(tasks []Task, name string, completed string) []Task {
    if completed == "true" {
        return append(tasks, Task{Name: name, Completed: true})
    } else {
        return append(tasks, Task{Name: name, Completed: false})
    }

}

func viewAllTasks(tasks []Task) {
    for _, task := range tasks {
        if task.Completed == true {
            fmt.Printf("[x] %s\n", task.Name)
        } else {
            fmt.Printf("[ ] %s\n", task.Name)
        }
    }
}

// completeTask marks the task at index as completed and returns its name.
// ok is false when the index is out of range.
func completeTask(tasks *[]Task, index int) (name string, ok bool) {
    if index < 0 || index >= len(*tasks) {
        return "", false
    }
    (*tasks)[index].Completed = true
    return (*tasks)[index].Name, true
}

func removeTask(tasks []Task, index int) ([]Task, string, bool) {
    if index < 0 || index >= len(tasks) {
        return tasks, "", false
    }

    name := tasks[index].Name
    return append(tasks[:index], tasks[index+1:]...), name, true
}

func main() {
    Read input
    var appName string
    var userName string
    fmt.Scanln(&appName)
    fmt.Scanln(&userName)

    // TODO: Write your code below
    // Define the Task struct
    // Create a slice of Task structs
    // Display welcome message and menu
    // Print current tasks count

    var tasks []Task = []Task{}
    fmt.Printf("Welcome to %s, %s!\n", appName, userName)
    fmt.Println("1. Add Task")
    fmt.Println("2. View Tasks")
    fmt.Println("3. Complete Task")
    fmt.Println("4. Remove Task")
    fmt.Println("5. Exit")
    fmt.Printf("Current tasks: %d\n", len(tasks))

    scanner := bufio.NewScanner(os.Stdin)

    scanner.Scan()
    numExisting, _ := strconv.Atoi(strings.TrimSpace(scanner.Text()))

    scanner.Scan()
    namesLine := scanner.Text()

    for i := 1; i <= numExisting; i++ {
        tasks = addTask(tasks, fmt.Sprintf("Current tasks: %d", i))
    }

    scanner.Scan()
    num, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
    if err != nil {
        fmt.Println("Invalid task index.")
        return
    }

    // Add each new task from the comma-separated list
    if strings.TrimSpace(namesLine) != "" {
        for _, name := range strings.Split(namesLine, ",") {
            item := strings.Split(name, ":")
            tasks = addTask(tasks, strings.TrimSpace(item[0]), strings.TrimSpace(item[1]))
            fmt.Printf("Task '%s' added!",strings.TrimSpace(item[0]))
        }
    }

    // for _, t := range tasks {
    //     fmt.Printf("Task: %s, Completed: %t\n", t.Name, t.Completed)
    // }
    // fmt.Printf("Total tasks: %d\n", len(tasks))

    tasks, name, ok := removeTask(tasks, num)

    viewAllTasks(tasks)

    if ok {
        fmt.Printf("Task '%s' removed successfully!\n", name)
    } else {
        fmt.Println("Invalid task index.")
    }

    completedCount := 0
    for _, task := range tasks {
        if task.Completed {
            completedCount++
        }
    }
    fmt.Printf("Total: %d tasks (%d completed, %d remaining)\n",
        len(tasks), completedCount, len(tasks)-completedCount)
}