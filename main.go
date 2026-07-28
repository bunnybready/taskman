package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const usage = `taskman - a simple task manager

Usage:
  taskman add <text> [+tag ...] [--due <date>] [--priority <high|med|low>]
  taskman list [+tag] [--priority <p>] [--overdue] [--today] [--week] [--pending] [--done]
  taskman done <id>
  taskman reopen <id>
  taskman delete <id>
  taskman edit <id> <new text>
  taskman due <id> <date|clear>
  taskman priority <id> <high|med|low|clear>
  taskman tag <id> [+add ...] [-remove ...]
  taskman search <word>
  taskman clear-done

Dates accept YYYY-MM-DD, today, tomorrow, +3d, +2w, or a weekday (e.g. friday).`

func main() {
	args := os.Args
	if len(args) == 1 {
		fmt.Println(usage)
		return
	}

	command := args[1]
	rest := args[2:]

	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println(err)
		return
	}
	path := filepath.Join(home, ".taskman", "tasks.json")

	store := NewStore(path)
	if err := store.Load(); err != nil {
		fmt.Println(err)
		return
	}

	switch command {
	case "add":
		handleAdd(store, rest)
	case "list":
		handleList(store, rest)
	case "done":
		handleDone(store, rest)
	case "reopen":
		handleReopen(store, rest)
	case "delete":
		handleDelete(store, rest)
	case "edit":
		handleEdit(store, rest)
	case "due":
		handleDue(store, rest)
	case "priority":
		handlePriority(store, rest)
	case "tag":
		handleTag(store, rest)
	case "search":
		handleSearch(store, rest)
	case "clear-done":
		handleClearDone(store, rest)
	case "help", "-h", "--help":
		fmt.Println(usage)
	default:
		fmt.Println("unknown command:", command)
		fmt.Println(usage)
	}
}

func handleAdd(store *Store, args []string) {
	var textParts, tags []string
	var due, priority string

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--due" || a == "-d":
			if i+1 >= len(args) {
				fmt.Println("--due requires a date")
				return
			}
			d, err := parseDueDate(args[i+1])
			if err != nil {
				fmt.Println(err)
				return
			}
			due = d
			i++
		case a == "--priority" || a == "-p":
			if i+1 >= len(args) {
				fmt.Println("--priority requires a level")
				return
			}
			p, err := normalizePriority(args[i+1])
			if err != nil {
				fmt.Println(err)
				return
			}
			priority = p
			i++
		case strings.HasPrefix(a, "+") && len(a) > 1:
			tags = append(tags, a[1:])
		default:
			textParts = append(textParts, a)
		}
	}

	if len(textParts) == 0 {
		fmt.Println("Add requires task text")
		return
	}
	text := strings.Join(textParts, " ")
	if err := store.Add(text, due, priority, tags); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("added task:", describeAdd(text, due, priority, tags))
}

func describeAdd(text, due, priority string, tags []string) string {
	out := text
	if due != "" {
		out += " (due " + due + ")"
	}
	if priority != "" {
		out += " !" + priority
	}
	for _, t := range tags {
		out += " +" + t
	}
	return out
}

// listFilter holds the active filters parsed from `list` arguments.
type listFilter struct {
	tags     []string
	priority string
	overdue  bool
	today    bool
	week     bool
	pending  bool
	done     bool
}

func (f listFilter) matches(t Task) bool {
	for _, tag := range f.tags {
		if !t.hasTag(tag) {
			return false
		}
	}
	if f.priority != "" && t.Priority != f.priority {
		return false
	}
	if f.pending && t.Done {
		return false
	}
	if f.done && !t.Done {
		return false
	}
	if f.overdue && !t.Overdue() {
		return false
	}
	if f.today && !dueOn(t, startOfToday()) {
		return false
	}
	if f.week && !dueWithinWeek(t) {
		return false
	}
	return true
}

func dueOn(t Task, day time.Time) bool {
	d, ok := t.Due()
	return ok && d.Equal(day)
}

func dueWithinWeek(t Task) bool {
	d, ok := t.Due()
	if !ok {
		return false
	}
	today := startOfToday()
	end := today.AddDate(0, 0, 7)
	return !d.Before(today) && d.Before(end)
}

func handleList(store *Store, args []string) {
	filter, err := parseListArgs(args)
	if err != nil {
		fmt.Println(err)
		return
	}

	if len(store.Tasks) == 0 {
		fmt.Println("No tasks yet")
		return
	}

	// Copy so sorting/filtering doesn't disturb stored order.
	tasks := make([]Task, 0, len(store.Tasks))
	for _, t := range store.Tasks {
		if filter.matches(t) {
			tasks = append(tasks, t)
		}
	}
	if len(tasks) == 0 {
		fmt.Println("No matching tasks")
		return
	}

	// Sort: pending before done, then by priority (high first), then by
	// soonest due date (undated last), then by ID.
	sort.SliceStable(tasks, func(i, j int) bool {
		a, b := tasks[i], tasks[j]
		if a.Done != b.Done {
			return !a.Done
		}
		if a.priorityRank() != b.priorityRank() {
			return a.priorityRank() < b.priorityRank()
		}
		da, aok := a.Due()
		db, bok := b.Due()
		if aok != bok {
			return aok
		}
		if aok && !da.Equal(db) {
			return da.Before(db)
		}
		return a.ID < b.ID
	})

	for _, t := range tasks {
		fmt.Println(formatTask(t))
	}
}

func formatTask(t Task) string {
	status := "[ ]"
	if t.Done {
		status = "[x]"
	}
	line := fmt.Sprintf("%s %d %s", status, t.ID, t.Text)
	if t.Priority != "" {
		line += " !" + t.Priority
	}
	if t.DueDate != "" {
		line += " (due " + t.DueDate + ")"
		if t.Overdue() {
			line += " OVERDUE"
		}
	}
	for _, tag := range t.Tags {
		line += " +" + tag
	}
	return line
}

func parseListArgs(args []string) (listFilter, error) {
	var f listFilter
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case strings.HasPrefix(a, "+") && len(a) > 1:
			f.tags = append(f.tags, a[1:])
		case a == "--priority" || a == "-p":
			if i+1 >= len(args) {
				return f, fmt.Errorf("--priority requires a level")
			}
			p, err := normalizePriority(args[i+1])
			if err != nil {
				return f, err
			}
			f.priority = p
			i++
		case a == "--overdue":
			f.overdue = true
		case a == "--today":
			f.today = true
		case a == "--week":
			f.week = true
		case a == "--pending":
			f.pending = true
		case a == "--done":
			f.done = true
		default:
			return f, fmt.Errorf("unknown list option: %s", a)
		}
	}
	return f, nil
}

func handleDone(store *Store, args []string) {
	id, ok := parseID(args, "done")
	if !ok {
		return
	}
	if err := store.Complete(id); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Marked task", id, "as done")
}

func handleReopen(store *Store, args []string) {
	id, ok := parseID(args, "reopen")
	if !ok {
		return
	}
	if err := store.Reopen(id); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Reopened task", id)
}

func handleDelete(store *Store, args []string) {
	id, ok := parseID(args, "delete")
	if !ok {
		return
	}
	if err := store.Delete(id); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Deleted task", id)
}

func handleEdit(store *Store, args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: taskman edit <id> <new text>")
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid ID")
		return
	}
	text := strings.Join(args[1:], " ")
	if err := store.Edit(id, text); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Updated task", id)
}

func handleDue(store *Store, args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: taskman due <id> <date|clear>")
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid ID")
		return
	}

	due := args[1]
	if due == "clear" {
		due = ""
	} else {
		d, perr := parseDueDate(due)
		if perr != nil {
			fmt.Println(perr)
			return
		}
		due = d
	}

	if err := store.SetDue(id, due); err != nil {
		fmt.Println(err)
		return
	}
	if due == "" {
		fmt.Println("Cleared due date for task", id)
	} else {
		fmt.Println("Set due date for task", id, "to", due)
	}
}

func handlePriority(store *Store, args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: taskman priority <id> <high|med|low|clear>")
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid ID")
		return
	}

	priority := ""
	if args[1] != "clear" {
		p, perr := normalizePriority(args[1])
		if perr != nil {
			fmt.Println(perr)
			return
		}
		priority = p
	}

	if err := store.SetPriority(id, priority); err != nil {
		fmt.Println(err)
		return
	}
	if priority == "" {
		fmt.Println("Cleared priority for task", id)
	} else {
		fmt.Println("Set priority for task", id, "to", priority)
	}
}

func handleTag(store *Store, args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: taskman tag <id> [+add ...] [-remove ...]")
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid ID")
		return
	}
	var add, remove []string
	for _, a := range args[1:] {
		switch {
		case strings.HasPrefix(a, "+") && len(a) > 1:
			add = append(add, a[1:])
		case strings.HasPrefix(a, "-") && len(a) > 1:
			remove = append(remove, a[1:])
		default:
			fmt.Printf("tags must start with + (add) or - (remove); got %q\n", a)
			return
		}
	}
	if err := store.UpdateTags(id, add, remove); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Updated tags for task", id)
}

func handleSearch(store *Store, args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: taskman search <word>")
		return
	}
	query := strings.ToLower(strings.Join(args, " "))
	found := false
	for _, t := range store.Tasks {
		if strings.Contains(strings.ToLower(t.Text), query) {
			fmt.Println(formatTask(t))
			found = true
		}
	}
	if !found {
		fmt.Println("No tasks match", strconv.Quote(query))
	}
}

func handleClearDone(store *Store, args []string) {
	removed, err := store.ClearDone()
	if err != nil {
		fmt.Println(err)
		return
	}
	if removed == 0 {
		fmt.Println("No completed tasks to clear")
		return
	}
	fmt.Println("Cleared", removed, "completed task(s)")
}

// parseID reads a single task ID from args, printing a usage message on error.
func parseID(args []string, command string) (int, bool) {
	if len(args) == 0 {
		fmt.Printf("%s requires a task ID\n", command)
		return 0, false
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Invalid ID")
		return 0, false
	}
	return id, true
}
