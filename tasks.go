package main

import (
	"errors"
	"fmt"
	"time"
)

// Priority levels for tasks
const (
	PriorityLow    = "low"
	PriorityMedium = "medium"
	PriorityHigh   = "high"
)

// Task represents a single task with its properties
type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Priority    string    `json:"priority"`
	Completed   bool      `json:"completed"`
	CreatedAt   time.Time `json:"created_at"`
}

// TaskList holds all tasks
type TaskList struct {
	Tasks  []Task `json:"tasks"`
	NextID int    `json:"next_id"`
}

// TODO: Implement these methods
// NewTaskList() *TaskList - Create and return a new TaskList
func NewTaskList() *TaskList {
	return &TaskList{
		Tasks:  []Task{},
		NextID: 1,
	}
}

// (tl *TaskList) AddTask(title, description, priority string) error - Add a new task to the list
// AddTask adds a task to the Tasklist and returns an error.
func (tl *TaskList) AddTask(title, description, priority string) error {
	if title == "" {
		return errors.New("title cannot be empty")
	}

	// Validate priority
	if priority != PriorityLow && priority != PriorityMedium && priority != PriorityHigh {
		return fmt.Errorf("invalid priority: %s", priority)
	}

	// Create new task
	task := Task{
		ID:          tl.NextID,
		Title:       title,
		Description: description,
		Priority:    priority,
		Completed:   false,
		CreatedAt:   time.Now(),
	}

	tl.Tasks = append(tl.Tasks, task)
	tl.NextID++

	return SaveTasks(tl)
}

// GetTask retrieves a specific task.
func GetTask(id int) (*Task, error) {
	listOfTasks, err := LoadTasks()
	if err != nil {
		return &Task{}, errors.New("Empty List of data")
	}

	for _, task := range listOfTasks.Tasks {
		if task.ID == id {
			return &task, nil
		}
	}
	return &Task{}, fmt.Errorf("Unable to find task with ID: %d", id)
}

// ListTasks returns all the tasks saved.
func ListTasks() ([]Task, error) {
	listOfTasks, err := LoadTasks()
	if err != nil {
		return []Task{}, errors.New("Empty List of data")
	}

	return listOfTasks.Tasks, nil
}

// CompleteTask marks that a task is completed.
func CompleteTask(id int) error {
	listOfTasks, err := LoadTasks()
	if err != nil {
		return errors.New("empty list of data")
	}

	for i := range listOfTasks.Tasks {
		if listOfTasks.Tasks[i].ID == id {
			listOfTasks.Tasks[i].Completed = true
			return SaveTasks(listOfTasks)
		}
	}

	return fmt.Errorf("task with id %d not found", id)
}

// DeleteTask deletes a task.
func DeleteTask(id int) error {
	listOfTasks, err := LoadTasks()
	if err != nil {
		return errors.New("Empty List of data")
	}

	for i, task := range listOfTasks.Tasks {
		if task.ID == id {
			listOfTasks.Tasks = append(listOfTasks.Tasks[:i], listOfTasks.Tasks[i+1:]...)
			return SaveTasks(listOfTasks)
		}
	}

	return fmt.Errorf("task with id %d not found", id)
}
