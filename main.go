package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const usage = `taskman - a simple task manager

Usage:
  taskman add <text> [+tag ...] [--due <date>] [--priority <high|med|low>] [--repeat <interval>]
  taskman list [+tag] [--priority <p>] [--overdue] [--today] [--week] [--pending] [--done]
  taskman done <id>
  taskman reopen <id>
  taskman delete <id>
  taskman edit <id> <new text>
  taskman due <id> <date|clear>
  taskman priority <id> <high|med|low|clear>
  taskman repeat <id> <daily|weekly|monthly|yearly|clear>
  taskman tag <id> [+add ...] [-remove ...]
  taskman search <word>
  taskman clear-done
  taskman stats
  taskman ui

Dates accept YYYY-MM-DD, today, tomorrow, +3d, +2w, or a weekday (e.g. friday),
with an optional time (e.g. "friday 2pm", "tomorrow 09:00").`

// exitCode is set non-zero by fail/failf and returned from the process once
// the command finishes.
var exitCode int

// fail prints an error message to stderr and marks the run as failed.
func fail(a ...any) {
	fmt.Fprintln(os.Stderr, a...)
	exitCode = 1
}

// failf is fail with a format string.
func failf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
	exitCode = 1
}

func main() {
	run()
	os.Exit(exitCode)
}

func run() {
	args := os.Args
	if len(args) == 1 {
		fmt.Println(usage)
		return
	}

	command := args[1]
	rest := args[2:]

	home, err := os.UserHomeDir()
	if err != nil {
		fail(err)
		return
	}
	path := filepath.Join(home, ".taskman", "tasks.json")

	store := NewStore(path)
	if err := store.Load(); err != nil {
		fail(err)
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
	case "repeat":
		handleRepeat(store, rest)
	case "tag":
		handleTag(store, rest)
	case "search":
		handleSearch(store, rest)
	case "clear-done":
		handleClearDone(store, rest)
	case "stats":
		handleStats(store, rest)
	case "ui":
		runTUI(store)
	case "help", "-h", "--help":
		fmt.Println(usage)
	default:
		fail("unknown command:", command)
		fmt.Println(usage)
	}
}

func handleAdd(store *Store, args []string) {
	var textParts, tags []string
	var due, priority, repeat string

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--due" || a == "-d":
			if i+1 >= len(args) {
				fail("--due requires a date")
				return
			}
			d, err := parseDueDate(args[i+1])
			if err != nil {
				fail(err)
				return
			}
			due = d
			i++
		case a == "--priority" || a == "-p":
			if i+1 >= len(args) {
				fail("--priority requires a level")
				return
			}
			p, err := normalizePriority(args[i+1])
			if err != nil {
				fail(err)
				return
			}
			priority = p
			i++
		case a == "--repeat" || a == "-r":
			if i+1 >= len(args) {
				fail("--repeat requires an interval")
				return
			}
			r, err := normalizeRepeat(args[i+1])
			if err != nil {
				fail(err)
				return
			}
			repeat = r
			i++
		case strings.HasPrefix(a, "+") && len(a) > 1:
			tags = append(tags, a[1:])
		default:
			textParts = append(textParts, a)
		}
	}

	if len(textParts) == 0 {
		fail("Add requires task text")
		return
	}
	if repeat != "" && due == "" {
		fail("a repeating task needs a due date (--due)")
		return
	}
	text := strings.Join(textParts, " ")
	if err := store.Add(text, due, priority, tags, repeat); err != nil {
		fail(err)
		return
	}
	fmt.Println("added task:", describeAdd(text, due, priority, repeat, tags))
}

func describeAdd(text, due, priority, repeat string, tags []string) string {
	out := text
	if due != "" {
		out += " (due " + due + ")"
	}
	if priority != "" {
		out += " !" + priority
	}
	if repeat != "" {
		out += " ~" + repeat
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
	if f.today && !dueToday(t) {
		return false
	}
	if f.week && !dueWithinWeek(t) {
		return false
	}
	return true
}

// dueToday reports whether the task falls on the current calendar day,
// regardless of any time of day.
func dueToday(t Task) bool {
	d, ok := t.Due()
	if !ok {
		return false
	}
	today := startOfToday()
	return !d.Before(today) && d.Before(today.AddDate(0, 0, 1))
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
		fail(err)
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

	sortTasks(tasks)

	for _, t := range tasks {
		fmt.Println(formatTask(t))
	}
}

// sortTasks orders tasks in place: pending before done, then by priority
// (high first), then by soonest due date (undated last), then by ID.
func sortTasks(tasks []Task) {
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
}

// sortedTasks returns a sorted copy of the store's tasks, leaving the
// store's own order untouched.
func sortedTasks(store *Store) []Task {
	tasks := make([]Task, len(store.Tasks))
	copy(tasks, store.Tasks)
	sortTasks(tasks)
	return tasks
}

func formatTask(t Task) string {
	// Completed tasks are dimmed as a whole. Their fields are left uncolored,
	// since each inner color's reset code would cancel the dim partway through.
	color := func(s, code string) string {
		if t.Done {
			return s
		}
		return paint(s, code)
	}

	status := "[ ]"
	if t.Done {
		status = "[x]"
	}
	line := fmt.Sprintf("%s %d %s", status, t.ID, t.Text)

	if t.Priority != "" {
		line += " " + color("!"+t.Priority, priorityColor(t.Priority))
	}
	if t.DueDate != "" {
		due := "(due " + t.DueDate + ")"
		switch {
		case t.Overdue():
			line += " " + color(due+" OVERDUE", cRed)
		case dueToday(t):
			line += " " + color(due, cYellow)
		default:
			line += " " + due
		}
	}
	if t.Repeat != "" {
		line += " " + color("~"+t.Repeat, cGray)
	}
	for _, tag := range t.Tags {
		line += " " + color("+"+tag, cCyan)
	}

	if t.Done {
		return paint(line, cDim)
	}
	return line
}

func priorityColor(p string) string {
	switch p {
	case PriorityHigh:
		return cRed + cBold
	case PriorityMed:
		return cYellow
	case PriorityLow:
		return cBlue
	default:
		return ""
	}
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
	rescheduled, err := store.Complete(id)
	if err != nil {
		fail(err)
		return
	}
	if rescheduled {
		i, _ := store.Find(id)
		fmt.Println("Completed and rescheduled task", id, "to", store.Tasks[i].DueDate)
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
		fail(err)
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
		fail(err)
		return
	}
	fmt.Println("Deleted task", id)
}

func handleEdit(store *Store, args []string) {
	if len(args) < 2 {
		fail("Usage: taskman edit <id> <new text>")
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fail("Invalid ID")
		return
	}
	text := strings.Join(args[1:], " ")
	if err := store.Edit(id, text); err != nil {
		fail(err)
		return
	}
	fmt.Println("Updated task", id)
}

func handleDue(store *Store, args []string) {
	if len(args) < 2 {
		fail("Usage: taskman due <id> <date|clear>")
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fail("Invalid ID")
		return
	}

	due := args[1]
	if due == "clear" {
		due = ""
	} else {
		d, perr := parseDueDate(due)
		if perr != nil {
			fail(perr)
			return
		}
		due = d
	}

	hadRepeat := false
	if i, ferr := store.Find(id); ferr == nil {
		hadRepeat = store.Tasks[i].Repeat != ""
	}
	if err := store.SetDue(id, due); err != nil {
		fail(err)
		return
	}
	if due == "" && hadRepeat {
		fmt.Println("Cleared due date and repeat for task", id)
	} else if due == "" {
		fmt.Println("Cleared due date for task", id)
	} else {
		fmt.Println("Set due date for task", id, "to", due)
	}
}

func handlePriority(store *Store, args []string) {
	if len(args) < 2 {
		fail("Usage: taskman priority <id> <high|med|low|clear>")
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fail("Invalid ID")
		return
	}

	priority := ""
	if args[1] != "clear" {
		p, perr := normalizePriority(args[1])
		if perr != nil {
			fail(perr)
			return
		}
		priority = p
	}

	if err := store.SetPriority(id, priority); err != nil {
		fail(err)
		return
	}
	if priority == "" {
		fmt.Println("Cleared priority for task", id)
	} else {
		fmt.Println("Set priority for task", id, "to", priority)
	}
}

func handleRepeat(store *Store, args []string) {
	if len(args) < 2 {
		fail("Usage: taskman repeat <id> <daily|weekly|monthly|yearly|clear>")
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fail("Invalid ID")
		return
	}

	repeat := ""
	if args[1] != "clear" {
		r, rerr := normalizeRepeat(args[1])
		if rerr != nil {
			fail(rerr)
			return
		}
		repeat = r
	}

	// A repeating task needs a due date to advance to.
	if repeat != "" {
		if i, ferr := store.Find(id); ferr == nil {
			if _, ok := store.Tasks[i].Due(); !ok {
				fail("set a due date first (taskman due", args[0], "<date>)")
				return
			}
		}
	}

	if err := store.SetRepeat(id, repeat); err != nil {
		fail(err)
		return
	}
	if repeat == "" {
		fmt.Println("Cleared repeat for task", id)
	} else {
		fmt.Println("Set task", id, "to repeat", repeat)
	}
}

func handleStats(store *Store, args []string) {
	total := len(store.Tasks)
	if total == 0 {
		fmt.Println("No tasks yet")
		return
	}

	var done, pending, overdue, today, week int
	byPriority := map[string]int{PriorityHigh: 0, PriorityMed: 0, PriorityLow: 0, "none": 0}
	for _, t := range store.Tasks {
		if t.Done {
			done++
		} else {
			pending++
		}
		if t.Overdue() {
			overdue++
		}
		if dueToday(t) {
			today++
		}
		if dueWithinWeek(t) {
			week++
		}
		p := t.Priority
		if p == "" {
			p = "none"
		}
		byPriority[p]++
	}

	fmt.Println("Tasks:", total)
	fmt.Printf("  pending: %d   done: %d\n", pending, done)
	fmt.Printf("  overdue: %d   due today: %d   due this week: %d\n", overdue, today, week)
	fmt.Printf("  priority: high %d, med %d, low %d, none %d\n",
		byPriority[PriorityHigh], byPriority[PriorityMed], byPriority[PriorityLow], byPriority["none"])
}

func handleTag(store *Store, args []string) {
	if len(args) < 2 {
		fail("Usage: taskman tag <id> [+add ...] [-remove ...]")
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fail("Invalid ID")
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
			failf("tags must start with + (add) or - (remove); got %q", a)
			return
		}
	}
	if err := store.UpdateTags(id, add, remove); err != nil {
		fail(err)
		return
	}
	fmt.Println("Updated tags for task", id)
}

func handleSearch(store *Store, args []string) {
	if len(args) == 0 {
		fail("Usage: taskman search <word>")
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
		fail(err)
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
		failf("%s requires a task ID", command)
		return 0, false
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fail("Invalid ID")
		return 0, false
	}
	return id, true
}
