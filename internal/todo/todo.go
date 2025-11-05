package todo

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// Item represents a todo item with text and completion status
type Item struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

// NewItem creates a new todo item with the specified text
func NewItem(text string) Item {
	return Item{
		Text: text,
		Done: false,
	}
}

// List represents a collection of todo items
type List struct {
	Items []Item
}

// NewList creates a new todo list with the specified items
func NewList() *List {
	return &List{
		Items: []Item{},
	}
}

// Add adds a new item to the list
func (l *List) Add(text string) {
	item := NewItem(text)
	l.Items = append(l.Items, item)
}

// Complete marks the item at the specified index as done
func (l *List) Complete(index int) error {
	if index < 0 || index >= len(l.Items) {
		return errors.New("Item index out of range")
	}
	l.Items[index].Done = true
	return nil
}

// Delete removes the item at the specified index from the list
func (l *List) Delete(index int) error {
	if index < 0 || index >= len(l.Items) {
		return errors.New("Item index out of range")
	}
	l.Items = append(l.Items[:index], l.Items[index+1:]...)
	return nil
}

// String returns a formatted string representation of the list
func (l *List) String() string {
	if len(l.Items) == 0 {
		return "No items"
	}

	result := "Todo List: \n"
	for i, item := range l.Items {
		status := " "
		if item.Done {
			status = "X"
		}
		result += fmt.Sprintf("%d. [%s] %s\n", i+1, status, item.Text)
	}

	return result
}

// Save writes the todo list to a file in JSON format
func (l *List) Save(filename string) error {
	data, err := json.Marshal(l)
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// Load reads a todo list from a file
func (l *List) Load(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, l)
}
