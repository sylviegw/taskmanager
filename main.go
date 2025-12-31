package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	// Load existing tasks
	taskList, err := LoadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}

	addCommand := flag.NewFlagSet("add", flag.ExitOnError)
	completeCommand := flag.NewFlagSet("complete", flag.ExitOnError)
	deleteCommand := flag.NewFlagSet("delete", flag.ExitOnError)

	command := os.Args[1]

	switch command {
	case "add":
		err := handleAdd(addCommand, taskList, os.Args[2:])
		if err != nil {
			fmt.Println("Error:", err)
		}
	case "list":
		tasklist, err := handleList()
		if err != nil {
			fmt.Println("Error:", err)
		}
		fmt.Println(tasklist)
	case "complete":
		err := handleComplete(completeCommand, os.Args[2:])
		if err != nil {
			fmt.Println("Error:", err)
		}
	case "delete":
		err := handleDelete(deleteCommand, os.Args[2:])
		if err != nil {
			fmt.Println("Error:", err)
		}
	default:
		fmt.Println("Unknown command:", command)
		printUsage()
	}
}

// printUsage displays help information
func printUsage() {}

// handleAdd handles adding a task
func handleAdd(addCommand *flag.FlagSet, taskList *TaskList, args []string) error {
	title := addCommand.String("title", "Buy groceries", "This is the title")
	description := addCommand.String("description", "Milk, Bread, Water", "This is the description")
	priority := addCommand.String("priority", "low", "This is the priority level")

	if err := addCommand.Parse(args); err != nil {
		return err
	}

	err := taskList.AddTask(*title, *description, *priority)
	if err != nil {
		return fmt.Errorf("Error: %s", err)
	}
	return nil
}

// handleList handles listing tasks
func handleList() ([]Task, error) {
	listOfTasks, err := ListTasks()
	if err != nil {
		return []Task{}, fmt.Errorf("Error: %s", err)
	}

	return listOfTasks, nil
}

// handleComplete Handles completing a task
func handleComplete(completeCommand *flag.FlagSet, args []string) error {
	id := completeCommand.Int("taskID", 1, "Task ID")
	if err := completeCommand.Parse(args); err != nil {
		return err
	}

	err := CompleteTask(*id)
	if err != nil {
		return fmt.Errorf("Error: %s", err)
	}

	return nil
}

// handleDelete Handles deleting a task
func handleDelete(deleteCommand *flag.FlagSet, args []string) error {
	id := deleteCommand.Int("taskID", 1, "Task ID")
	if err := deleteCommand.Parse(args); err != nil {
		return err
	}

	err := DeleteTask(*id)
	if err != nil {
		return fmt.Errorf("Error: %s", err)
	}

	return nil
}
