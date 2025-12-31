package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const dataFile = "tasks.json"

// SaveTasks saves tasks to JSON file
func SaveTasks(taskList *TaskList) error {
	jsonData, err := json.Marshal(taskList)
	if err != nil {
		fmt.Println("Error marshalling to JSON:", err)
		return nil
	}

	return os.WriteFile(dataFile, jsonData, 0644)
}

// LoadTasks Loads tasks from JSON file
func LoadTasks() (*TaskList, error) {
	// Check if file exists
	if _, err := os.Stat(dataFile); os.IsNotExist(err) {
		return NewTaskList(), nil
	}

	file, err := os.ReadFile(dataFile)
	if err != nil {
		return &TaskList{}, err
	}

	newList := TaskList{}

	err = json.Unmarshal(file, &newList)
	if err != nil {
		return &TaskList{}, err
	}

	return &newList, nil
}
