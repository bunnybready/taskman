package main
import(
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

func main(){

args:= os.Args

if len(args) == 1{
	fmt.Println("Usage: taskman <add|list|done|delete|due>")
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
err = store.Load()
if err != nil {
    fmt.Println(err)
    return
}
switch command {
case "add":
	handleAdd(store, rest)
case "done":
	handleDone(store, rest)
case "delete":
	handleDelete(store, rest)
case "due":
	handleDue(store, rest)
case "list":
	handleList(store, rest)
default:
	fmt.Println("unknown command" + command)
}
}

func handleAdd(store *Store, args []string) {
	textParts, due, err := parseAddArgs(args)
	if err != nil {
		fmt.Println(err)
		return
	}
	if len(textParts) == 0 {
		fmt.Println("Add requires task text")
		return
	}
	text := strings.Join(textParts, " ")
	if err := store.Add(text, due); err != nil {
		fmt.Println(err)
		return
	}
	if due != "" {
		fmt.Println("added task:", text, "(due", due+")")
	} else {
		fmt.Println("added task:", text)
	}
}

// parseAddArgs splits add arguments into the task text and an optional due
// date given via --due YYYY-MM-DD. The date is validated before returning.
func parseAddArgs(args []string) (text []string, due string, err error) {
	for i := 0; i < len(args); i++ {
		if args[i] == "--due" {
			if i+1 >= len(args) {
				return nil, "", fmt.Errorf("--due requires a date in YYYY-MM-DD format")
			}
			due = args[i+1]
			if _, perr := time.Parse(dateLayout, due); perr != nil {
				return nil, "", fmt.Errorf("invalid due date %q, expected YYYY-MM-DD", due)
			}
			i++ // skip the date value
			continue
		}
		text = append(text, args[i])
	}
	return text, due, nil
}

func handleList(store *Store, args []string){
	if len(store.Tasks) == 0 {
		fmt.Println("No tasks yet")
		return
	}

	// Sort a copy so soonest-due tasks come first; tasks without a due date
	// sort last, and ties keep their original (insertion) order.
	tasks := make([]Task, len(store.Tasks))
	copy(tasks, store.Tasks)
	sort.SliceStable(tasks, func(i, j int) bool {
		di, iok := tasks[i].Due()
		dj, jok := tasks[j].Due()
		if iok != jok {
			return iok // task with a due date comes before one without
		}
		if !iok {
			return false // neither has a due date: keep original order
		}
		return di.Before(dj)
	})

	for _, t := range tasks {
		status := "[ ]"
		if t.Done {
			status = "[x]"
		}
		line := fmt.Sprintf("%s %d %s", status, t.ID, t.Text)
		if t.DueDate != "" {
			line += " (due " + t.DueDate + ")"
			if t.Overdue() {
				line += " OVERDUE"
			}
		}
		fmt.Println(line)
	}
}

// handleDue changes (or clears) the due date of an existing task:
//   taskman due <id> <YYYY-MM-DD>   set/replace the due date
//   taskman due <id> clear          remove the due date
func handleDue(store *Store, args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: taskman due <id> <YYYY-MM-DD|clear>")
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
	} else if _, perr := time.Parse(dateLayout, due); perr != nil {
		fmt.Printf("invalid due date %q, expected YYYY-MM-DD\n", due)
		return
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

func handleDone(store *Store, args []string){
	if len(args) == 0 {
		fmt.Println("Done requires a task ID")
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil{
		fmt.Println("Invalid ID")
		return
	}

	err = store.Complete(id)
	if err!= nil{
		fmt.Println(err)
		return
	}
	fmt.Println("Marked task ", id," as done")
}

func handleDelete(store *Store, args []string){
	if len(args) == 0{
		fmt.Println("Delete requires a task ID")
		return
	}
	id, err := strconv.Atoi(args[0])
	if err != nil{
		fmt.Println(err)
		return
	}
	err = store.Delete(id)
	if err != nil{
		fmt.Println(err)
		return
	}
	fmt.Println("Deleted task ", id)
}