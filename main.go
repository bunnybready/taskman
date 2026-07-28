package main
import(
	"fmt"
	"os"
	"path/filepath"
)

func main(){

args:= os.Args

if len(args) == 1{
	fmt.Println("Usage: taskman <add|list|done|delete>")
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
case "list":
	handleList(store, rest)
default:
	fmt.Println("unknown command" + command)
}
}

func handleAdd(store *Store, args []string) {
	if len(args) == 0 {
		fmt.Println("Add requires task text")
		return
	}
	var due *time.Time
	textArgs := args

	for i := 0; i < len(args); i++ {
		if args[i] == "--due"{
			if i+1 >= len(args) {
				fmt.Println("due requires a date (YYY-MM-DD)")
				return
			}
			parseDate, err := time.Parse("2006-01-02", args[i+1])
			if err != nil {
				fmt.Println("Invalid date format. Use YYYY-MM-DD.")
				return
			}
			due = &parseDate
			textArgs = args[:i]
			break
		}
	}
	text = strings.Join(textArgs, " ")
	err := store.Add(text, due)
	if err != nil {
		fmt.Println(err)
		return
	}
	println("added task:", text)
	}

func handleList(store *Store, args []string){
	if len(store.Tasks) == 0 {
		fmt.Println("No tasks yet")
		return
	}

	for _, t := range store.Tasks {
		status := "[ ]"
		if t.Done {
			status = "[x]"
		}
		fmt.Println(status, t.ID, t.Text)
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