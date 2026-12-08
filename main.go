package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	switch command {
	case "help", "-h", "--help":
		printUsage()
		return
	case "add", "list", "ls", "done", "complete", "delete", "rm":
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}

	store, err := NewStore()
	if err != nil {
		fatal(err)
	}

	switch command {
	case "add":
		cmdAdd(store, os.Args[2:])
	case "list", "ls":
		cmdList(store, os.Args[2:])
	case "done", "complete":
		cmdDone(store, os.Args[2:])
	case "delete", "rm":
		cmdDelete(store, os.Args[2:])
	}
}

func cmdAdd(store *Store, args []string) {
	if len(args) == 0 {
		fatal(fmt.Errorf("usage: todo add <task text>"))
	}
	text := strings.TrimSpace(strings.Join(args, " "))
	if text == "" {
		fatal(fmt.Errorf("task text cannot be empty"))
	}

	var task Task
	if err := store.Update(func(state *taskState) error {
		var err error
		task, err = state.add(text)
		return err
	}); err != nil {
		fatal(err)
	}
	fmt.Printf("Added task #%d: %s\n", task.ID, task.Text)
}

func cmdList(store *Store, args []string) {
	if len(args) > 1 {
		fatal(fmt.Errorf("usage: todo list [filter]"))
	}
	filter := "pending"
	if len(args) > 0 {
		switch args[0] {
		case "--all", "-a", "all":
			filter = "all"
		case "--done", "-d", "done":
			filter = "done"
		case "--pending", "-p", "pending":
			filter = "pending"
		default:
			fatal(fmt.Errorf("unknown list filter: %s (use --all, --done, or --pending)", args[0]))
		}
	}

	tasks, err := store.Load()
	if err != nil {
		fatal(err)
	}

	var shown []Task
	for _, t := range tasks {
		switch filter {
		case "done":
			if t.Done {
				shown = append(shown, t)
			}
		case "pending":
			if !t.Done {
				shown = append(shown, t)
			}
		default:
			shown = append(shown, t)
		}
	}

	if len(shown) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	for _, t := range shown {
		box := "[ ]"
		if t.Done {
			box = "[x]"
		}
		fmt.Printf("%s #%d  %s\n", box, t.ID, t.Text)
	}
}

func cmdDone(store *Store, args []string) {
	id, err := parseID(args, "todo done <id>")
	if err != nil {
		fatal(err)
	}
	if err := store.Update(func(state *taskState) error {
		for i := range state.Tasks {
			task := &state.Tasks[i]
			if task.ID == id {
				if !task.Done {
					task.Done = true
					completedAt := time.Now()
					task.CompletedAt = &completedAt
				}
				return nil
			}
		}
		return fmt.Errorf("no task with id %d", id)
	}); err != nil {
		fatal(err)
	}
	fmt.Printf("Completed task #%d\n", id)
}

func cmdDelete(store *Store, args []string) {
	id, err := parseID(args, "todo delete <id>")
	if err != nil {
		fatal(err)
	}
	if err := store.Update(func(state *taskState) error {
		for i, task := range state.Tasks {
			if task.ID == id {
				state.Tasks = append(state.Tasks[:i], state.Tasks[i+1:]...)
				return nil
			}
		}
		return fmt.Errorf("no task with id %d", id)
	}); err != nil {
		fatal(err)
	}
	fmt.Printf("Deleted task #%d\n", id)
}

func parseID(args []string, usage string) (int, error) {
	if len(args) != 1 {
		return 0, fmt.Errorf("usage: %s", usage)
	}
	id, err := strconv.Atoi(args[0])
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid task id: %s", args[0])
	}
	return id, nil
}

func printUsage() {
	fmt.Print(`todo - a simple task manager

Usage:
  todo add <text>         Add a new task
  todo list [filter]      List tasks (filter: --all, --done, --pending; default: --pending)
  todo done <id>          Mark a task as complete
  todo delete <id>        Delete a task
  todo help               Show this help message

Tasks are stored in ~/.muhammed-todo/tasks.json
`)
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(1)
}
