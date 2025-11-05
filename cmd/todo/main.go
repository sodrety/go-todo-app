package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/sodrety/go-todo-app/internal/todo"
)

const (
	todoFile = "todos.json"
)

func main() {
	// Define flags
	interactiveFlag := flag.Bool("i", false, "Run in interactive mode")
	helpFlag := flag.Bool("h", false, "Show help information")

	// Parse flags but keep access to non-flag arguments
	flag.Parse()
	args := flag.Args()

	// Show help if the -h flag is provided
	if *helpFlag {
		printHelp()
		return
	}

	//Load Existing Todos
	todoList := todo.NewList()
	if _, err := os.Stat(todoFile); err == nil {
		if err := todoList.Load(todoFile); err != nil {
			fmt.Fprintln(os.Stderr, "Error loading todos: ", err)
			os.Exit(1)
		}
	}

	// Handle interactive mode flag
	if *interactiveFlag {
		runInteractive(todoList)
		return
	}

	// Process command line arguments
	// args := os.Args[1:]

	if len(args) == 0 {
		// Default action: print the todo list
		fmt.Println(todoList)
		return
	}

	//Get the command
	command := args[0]

	switch command {
	case "add":
		if len(args) < 2 {
			fmt.Println("Error: missing todo text")
			os.Exit(1)
		}

		// Join all remaining arguments as the todo text
		text := strings.Join(args[1:], "")
		todoList.Add(text)
		saveTodos(todoList)
		fmt.Println("Added:", text)

	case "list":
		fmt.Println(todoList)

	case "complete":
		if len(args) < 2 {
			fmt.Println("Error: missing todo index")
			os.Exit(1)
		}

		num, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Println("Error: invalid item number:", args[1])
			os.Exit(1)
		}

		if err := todoList.Complete(num - 1); err != nil {
			fmt.Fprintln(os.Stderr, "Error completing todo:", err)
			os.Exit(1)
		}

		saveTodos(todoList)
		fmt.Println("Marked item as completed")

	case "delete":
		if len(args) < 2 {
			fmt.Println("Error: missing todo index")
			os.Exit(1)
		}

		num, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Println("Error: invalid item number:", args[1])
			os.Exit(1)
		}

		if err := todoList.Delete(num - 1); err != nil {
			fmt.Fprintln(os.Stderr, "Error deleting todo:", err)
			os.Exit(1)
		}

		saveTodos(todoList)
		fmt.Println("Deleted item")

	case "help":
		printHelp()

	default:
		fmt.Printf("Unknown command: %s\n", command)
		fmt.Println("Available commands: add, list")
		os.Exit(1)
	}
}

func saveTodos(list *todo.List) {
	if err := list.Save(todoFile); err != nil {
		fmt.Fprintln(os.Stderr, "Error saving todos: ", err)
		os.Exit(1)
	}
}

func runInteractive(list *todo.List) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n" + list.String())
		fmt.Println("\nCommands:")
		fmt.Println("  add <text>    - Add a new todo")
		fmt.Println("  complete <n>  - Mark item n as completed")
		fmt.Println("  delete <n>    - Delete item n")
		fmt.Println("  help          - Show this help message")
		fmt.Println("  quit          - Exit the program")
		fmt.Print("\n> ")

		if !scanner.Scan() {
			break
		}

		input := scanner.Text()
		parts := strings.SplitN(input, " ", 2)
		cmd := parts[0]

		switch cmd {
		case "add":
			if len(parts) < 2 {
				fmt.Println("Error: missing todo text")
				continue
			}
			list.Add(parts[1])
			saveTodos(list)
			fmt.Println("Added:", parts[1])

		case "complete":
			if len(parts) < 2 {
				fmt.Println("Error: missing item number")
				continue
			}
			num, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println("Error: invalid item number")
				continue
			}
			if err := list.Complete(num - 1); err != nil {
				fmt.Println("Error:", err)
				continue
			}
			saveTodos(list)
			fmt.Println("Marked item as completed")
		case "delete":
			if len(parts) < 2 {
				fmt.Println("Error: missing item number")
				continue
			}
			num, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println("Error: invalid item number")
				continue
			}
			if err := list.Delete(num - 1); err != nil {
				fmt.Println("Error:", err)
				continue
			}
			saveTodos(list)
			fmt.Println("Deleted item")

		case "quit", "exit":
			return

		default:
			fmt.Println("Unknown command:", cmd)
		}
	}
}

func printHelp() {
	helpText := `
Todo - A simple command line todo manager

Usage:
  todo [command] [arguments]
  todo [flags]

Commands:
  add <text>     Add a new todo item
  list           List all todo items
  complete <n>   Mark item n as completed
  delete <n>     Delete item n
  help           Show this help message

Flags:
  -h             Show this help message
  -i             Run in interactive mode

Examples:
  todo add "Learn Go testing"
  todo list
  todo complete 2
  todo -i
`
	fmt.Println(helpText)
}
