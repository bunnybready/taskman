# FirstGoProject — taskman

A simple command-line task manager written in Go. Tasks are stored as JSON in
`~/.taskman/tasks.json`.

## Build

```sh
go build -o taskman .
```

## Commands

| Command | Description |
|---|---|
| `add <text> [+tag ...] [--due <date>] [--priority <p>] [--repeat <interval>]` | Add a task |
| `list [+tag] [--priority <p>] [--overdue] [--today] [--week] [--pending] [--done]` | List tasks (filtered) |
| `done <id>` | Mark complete (recurring tasks roll to the next occurrence) |
| `reopen <id>` | Un-complete a task |
| `delete <id>` | Remove a task |
| `edit <id> <new text>` | Change a task's text |
| `due <id> <date\|clear>` | Set or clear a due date |
| `priority <id> <high\|med\|low\|clear>` | Set or clear priority |
| `repeat <id> <daily\|weekly\|monthly\|yearly\|clear>` | Set or clear a repeat interval |
| `tag <id> [+add ...] [-remove ...]` | Add/remove tags |
| `search <word>` | Find tasks by text |
| `clear-done` | Remove all completed tasks |
| `stats` | Show a summary (counts by status, due window, and priority) |

## Dates

Due dates accept several formats:

- Absolute: `2026-08-01`
- Keywords: `today`, `tomorrow`, `yesterday`
- Offsets: `+3d` (days), `+2w` (weeks), `+5` (days)
- Weekdays: `friday`, `mon`, … (the next such day, on or after today)

An optional time of day may follow the date (24-hour or am/pm):

- `"friday 2pm"`, `"tomorrow 09:00"`, `"2026-08-01 17:30"`

Date-only tasks become overdue once the day passes; timed tasks once the
moment passes.

## Recurring tasks

`--repeat daily|weekly|monthly|yearly` (with a due date) makes a task recur.
Completing it rolls its due date forward to the next occurrence instead of
marking it done, so it stays on your list.

## Color

Output is colorized when writing to a terminal (overdue in red, due-today in
yellow, priority and tags highlighted). Set `NO_COLOR` to disable, or
`TASKMAN_FORCE_COLOR=1` to force it on when piping.

## Priorities

`high`, `med`, `low` (aliases: `h`/`m`/`l`, or `1`/`2`/`3`). Overdue, incomplete
tasks are flagged `OVERDUE` in the listing.

## Listing order

`list` sorts pending tasks before completed ones, then by priority (high first),
then by soonest due date (undated last), then by ID.

## Examples

```sh
taskman add "write report" +work --priority high --due friday
taskman add "buy groceries" +home --due tomorrow
taskman list +home --pending
taskman list --overdue
taskman due 2 +3d
taskman done 1
taskman clear-done
```
