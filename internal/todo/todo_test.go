package todo

import (
	"os"
	"testing"
)

func TestNewItem(t *testing.T) {
	item := NewItem("Learn Go")

	if item.Text != "Learn Go" {
		t.Errorf("Expected item text to be 'Learn Go', got '%s'", item.Text)
	}

	if item.Done {
		t.Errorf("Expected item done to be false, got '%t'", item.Done)
	}
}

func TestAddItem(t *testing.T) {
	list := NewList()
	list.Add("Buy Book")

	if len(list.Items) != 1 {
		t.Errorf("Expected 1 item in the list %d", len(list.Items))
	}

	if list.Items[0].Text != "Buy Book" {
		t.Errorf("Expected Text to be 'Buy Book', got '%s'", list.Items[0].Text)
	}

}

func TestCompleteItem(t *testing.T) {
	list := NewList()
	list.Add("Save Money")

	err := list.Complete(0)
	if err != nil {
		t.Errorf("Expected no error, got '%v'", err)
	}

	if !list.Items[0].Done {
		t.Errorf("Expected item done to be true, got '%t'", list.Items[0].Done)
	}

	// Test complete item with invalid index
	err = list.Complete(1)
	if err == nil {
		t.Errorf("Expected error, got nil")
	}
}

func TestDeleteItem(t *testing.T) {
	list := NewList()
	list.Add("Task 1")
	list.Add("Task 2")

	err := list.Delete(0)
	if err != nil {
		t.Errorf("Expected no error, got '%v'", err)
	}

	if len(list.Items) != 1 {
		t.Errorf("Expected 1 item in the list %d", len(list.Items))
	}

	if list.Items[0].Text != "Task 2" {
		t.Errorf("Expected Text to be 'Task 2', got '%s'", list.Items[0].Text)
	}

}

func TestSaveAndLoad(t *testing.T) {
	// Create a temporary file for testing
	tmpfile, err := os.CreateTemp("", "todo-test")
	if err != nil {
		t.Fatalf("Could not create temp file: %v", err)
	}
	// tear down
	defer os.Remove(tmpfile.Name())

	//create and save a list
	list := NewList()
	list.Add("Task 1")
	list.Add("Task 2")
	list.Complete(0)

	if err := list.Save(tmpfile.Name()); err != nil {
		t.Fatalf("Failed to save list: %v", err)
	}

	// Load the list from the file
	loadedList := NewList()
	if err := loadedList.Load(tmpfile.Name()); err != nil {
		t.Fatalf("Failed to load list: %v", err)
	}

	// Verify the loaded list matches the original
	if len(loadedList.Items) != 2 {
		t.Errorf("Expected 2 items, got %d", len(loadedList.Items))
	}

	if !loadedList.Items[0].Done {
		t.Error("Expected first item to be completed")
	}

	if loadedList.Items[0].Text != "Task 1" {
		t.Errorf("Expected text 'Task 1', got '%s'", loadedList.Items[0].Text)
	}
}
