# taskman

A fast, keyboard-driven task manager for the terminal, written in Go.

Use it as a classic command-line tool (`taskman add`, `taskman list`, …) or
open the full-screen interactive mode with `taskman ui`. Tasks support due
dates written in plain language, priorities, tags and repeating schedules, and
are saved locally as JSON.

```sh
taskman add "write report" +work --priority high --due "friday 2pm"
taskman list --week
```

## Features

- **Two interfaces:** scriptable CLI commands, plus an interactive terminal UI
  built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and
  [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- **Natural due dates:** `tomorrow`, `friday`, `+3d`, `+2w`, `2026-08-01`, with
  an optional time such as `2pm` or `17:30`
- **Recurring tasks:** daily, weekly, monthly or yearly. Completing one rolls it
  to the next occurrence, and monthly repeats handle short months (Jan 31 → Feb 28)
- **Priorities and tags,** with filtering by tag, priority, status and due window
- **Smart ordering:** pending tasks first, then by priority, then by due date
- **Colour output:** overdue tasks in red and tasks due today in yellow. Colours
  adapt to light and dark terminals and respect `NO_COLOR`
- **Safe storage:** the task file is written to a temporary file and then
  renamed into place, so a crash mid-save can't corrupt your tasks

## Installation

Requires **Go 1.26** or newer.

```sh
git clone <your-repo-url>
cd <repo-folder>
go build -o taskman .
```

Then move the `taskman` binary somewhere on your `PATH`, for example:

```sh
mv taskman ~/.local/bin/
```

## Quick start

```sh
taskman add "buy groceries" +home --due tomorrow
taskman add "write report" +work -p high -d "friday 2pm"
taskman add "water plants" --due today --repeat daily

taskman list               # everything, sorted
taskman list +work         # only tasks tagged "work"
taskman done 1             # mark task 1 complete
taskman ui                 # open the interactive interface
```

## Interactive mode

Run `taskman ui` to manage tasks in a full-screen view.

| Key | Action |
|---|---|
| `↑` / `k`, `↓` / `j` | Move up / down |
| `enter` / `space` | Toggle done (recurring tasks reschedule) |
| `a` | Add a task |
| `e` | Edit the selected task's text |
| `d` | Set the due date (type `clear` or leave empty to remove it) |
| `t` | Add or remove tags (`+urgent -old`) |
| `p` | Cycle priority: none → low → med → high |
| `r` | Cycle repeat: none → daily → weekly → monthly → yearly |
| `x` | Delete (asks for confirmation) |
| `h` | Hide / show completed tasks |
| `/` | Search by text and/or `+tag` (submit empty to clear) |
| `?` | Show all key bindings |
| `q` / `ctrl+c` | Quit |

The header shows live counts of pending, done and overdue tasks.

## Commands

| Command | Description |
|---|---|
| `add <text> [+tag ...] [--due <date>] [--priority <p>] [--repeat <interval>]` | Add a task (short flags: `-d`, `-p`, `-r`) |
| `list [+tag ...] [--priority <p>] [--overdue] [--today] [--week] [--pending] [--done]` | List tasks. All filters must match |
| `done <id>` | Mark a task complete (recurring tasks roll forward instead) |
| `reopen <id>` | Mark a completed task as not done |
| `edit <id> <new text>` | Change a task's text |
| `due <id> <date\|clear>` | Set or clear a due date. Clearing it also clears any repeat |
| `priority <id> <high\|med\|low\|clear>` | Set or clear the priority |
| `repeat <id> <daily\|weekly\|monthly\|yearly\|clear>` | Set or clear a repeat (the task needs a due date) |
| `tag <id> [+add ...] [-remove ...]` | Add and/or remove tags |
| `search <text>` | Find tasks whose text contains the given words |
| `delete <id>` | Remove a task |
| `clear-done` | Remove all completed tasks |
| `stats` | Show counts by status, due window and priority |
| `ui` | Open the interactive interface |
| `help` | Show usage |

Task IDs never change, even after `delete` or `clear-done`, so an ID always
refers to the same task.

### List filters

| Filter | Shows |
|---|---|
| `+tag` | Tasks with that tag (repeat it to require several tags) |
| `--priority <p>` | Tasks with that priority |
| `--pending` / `--done` | Incomplete / completed tasks |
| `--overdue` | Incomplete tasks past their due date |
| `--today` | Tasks due today |
| `--week` | Tasks due in the next 7 days, including today |

## Due dates

| Format | Example |
|---|---|
| ISO date | `2026-08-01` |
| Keyword | `today`, `tomorrow`, `yesterday` |
| Offset | `+3d` (days), `+2w` (weeks), `+5` (days) |
| Weekday | `friday`, `fri`, `mon`, … (the next one, counting today) |

Add a time after the date in 24-hour or am/pm form. Quote it on the command
line because it contains a space:

```sh
taskman add "dentist" --due "tuesday 9:30am"
taskman due 4 "2026-08-01 17:30"
```

A task with only a date becomes overdue once that day has passed. A task with
a time becomes overdue as soon as that time has passed.

## Priorities and repeats

- **Priority:** `high`, `med`, `low`. Also accepted: `h`/`m`/`l`, `1`/`2`/`3`,
  `medium`.
- **Repeat:** `daily`, `weekly`, `monthly`, `yearly`. Also accepted: `d`, `w`,
  `mo`, `y`, `annually`.

A repeating task must have a due date. When you complete it, its due date moves
forward by one interval and the task stays on your list.

## Colour

Colour is on when output goes to a terminal and off when it is piped.

- `NO_COLOR=1` turns colour off
- `TASKMAN_FORCE_COLOR=1` forces colour on, even when piping (e.g. into `less -R`)

## Data storage

Tasks are stored in `~/.taskman/tasks.json`. The directory is created
automatically on the first save, and the file is plain JSON, so it is easy to
back up or inspect:

```json
[
  {
    "id": 1,
    "text": "write report",
    "done": false,
    "due_date": "2026-08-07 14:00",
    "priority": "high",
    "tags": ["work"]
  }
]
```

## Development

Run the tests:

```sh
go test ./...
```

Project layout:

| File | Purpose |
|---|---|
| `main.go` | CLI entry point, argument parsing and command handlers |
| `tui.go` | Interactive terminal UI (Bubble Tea model, key bindings, rendering) |
| `store.go` | Loading, saving and editing tasks in the JSON file |
| `task.go` | `Task` type, overdue checks, priority ranking and recurrence |
| `dates.go` | Parsing due dates, times, priorities and repeat intervals |
| `color.go` | ANSI colour output for the CLI |
| `*_test.go` | Unit tests |
