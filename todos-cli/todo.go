package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/aquasecurity/table"
)

type Todo struct {
	Title       string
	Description string
	Completed   bool
	CreatedAt   time.Time
	CompletedAt *time.Time
}

type Todos []Todo

func (todos *Todos) add(title string, desc string) {
	todo := Todo{
		Title:       title,
		Description: desc,
		Completed:   false,
		CreatedAt:   time.Now(),
	}
	*todos = append(*todos, todo)
}

func (todos *Todos) validateIndex(idx int) error {
	if idx < 0 || idx >= len(*todos) {
		err := errors.New("Invalid Index")
		fmt.Println(err)
		return err
	}

	return nil
}

func (todos *Todos) delete(idx int) error {
	t := *todos
	if err := t.validateIndex(idx); err != nil {
		return err
	}
	*todos = append(t[:idx], t[idx+1:]...)
	return nil
}

func (todos *Todos) toggle(idx int) error {
	t := *todos
	if err := t.validateIndex(idx); err != nil {
		return err
	}
	isCompleted := t[idx].Completed
	if !isCompleted {
		completionTime := time.Now()
		t[idx].CompletedAt = &completionTime
	}
	t[idx].Completed = !isCompleted
	return nil
}

func (todos *Todos) edit(idx int, title string) error {
	t := *todos
	if err := t.validateIndex(idx); err != nil {
		return err
	}
	t[idx].Title = title
	return nil
}

func (todos *Todos) print() {
	t := *todos
	table := table.New(os.Stdout)
	table.SetHeaders("ID", "Title", "Description", "isComplete", "CreatedAt", "CompletedAt")
	for i := 0; i < len(*todos); i++ {
		todo := t[i]
		completed := "❌"
		completedAt := ""
		if todo.Completed {
			completed = "✅"
			completedAt = todo.CompletedAt.Format(time.RFC1123)
		}
		table.AddRow(strconv.Itoa(i), todo.Title, todo.Description, completed, todo.CreatedAt.Format(time.RFC1123), completedAt)
	}
	table.Render()
}
