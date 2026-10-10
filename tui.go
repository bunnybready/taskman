package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Styles ---------------------------------------------------------------

// Colors adapt to the terminal background: lipgloss picks the Dark value on
// dark terminals and the Light value on light ones. Grays are kept well away
// from the background so secondary text stays readable.
var (
	colorSubtle  = lipgloss.AdaptiveColor{Light: "238", Dark: "252"}
	colorDone    = lipgloss.AdaptiveColor{Light: "242", Dark: "248"}
	colorRepeat  = lipgloss.AdaptiveColor{Light: "240", Dark: "250"}
	colorYellow  = lipgloss.AdaptiveColor{Light: "130", Dark: "220"}
	colorCyan    = lipgloss.AdaptiveColor{Light: "30", Dark: "51"}
	colorBlue    = lipgloss.AdaptiveColor{Light: "25", Dark: "75"}
	colorGreen   = lipgloss.AdaptiveColor{Light: "28", Dark: "48"}
	colorRed     = lipgloss.AdaptiveColor{Light: "160", Dark: "203"}
	colorAccent  = lipgloss.AdaptiveColor{Light: "162", Dark: "212"}
	colorHelpKey = lipgloss.AdaptiveColor{Light: "236", Dark: "254"}
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15")).
			Background(lipgloss.Color("62")).
			Padding(0, 1)

	subtleStyle       = lipgloss.NewStyle().Foreground(colorSubtle)
	selectedRowStyle  = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	doneRowStyle      = lipgloss.NewStyle().Foreground(colorDone).Strikethrough(true)
	overdueStyle      = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	dueTodayStyle     = lipgloss.NewStyle().Foreground(colorYellow)
	tagStyle          = lipgloss.NewStyle().Foreground(colorCyan)
	repeatStyle       = lipgloss.NewStyle().Foreground(colorRepeat)
	priorityHighStyle = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	priorityMedStyle  = lipgloss.NewStyle().Foreground(colorYellow)
	priorityLowStyle  = lipgloss.NewStyle().Foreground(colorBlue)
	errorStyle        = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	successStyle      = lipgloss.NewStyle().Foreground(colorGreen)
	inputPromptStyle  = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	inputBoxStyle     = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("62")).
				Padding(0, 1)
	confirmBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorRed).
			Padding(0, 1)
)

func priorityStyle(p string) lipgloss.Style {
	switch p {
	case PriorityHigh:
		return priorityHighStyle
	case PriorityMed:
		return priorityMedStyle
	case PriorityLow:
		return priorityLowStyle
	default:
		return lipgloss.NewStyle()
	}
}

// Key bindings -----------------------------------------------------------

type keyMap struct {
	Up       key.Binding
	Down     key.Binding
	Toggle   key.Binding
	Add      key.Binding
	Edit     key.Binding
	Delete   key.Binding
	Priority key.Binding
	Due      key.Binding
	Tags     key.Binding
	Repeat   key.Binding
	HideDone key.Binding
	Filter   key.Binding
	Help     key.Binding
	Quit     key.Binding
	Confirm  key.Binding
	Cancel   key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		Up:       key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:     key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Toggle:   key.NewBinding(key.WithKeys("enter", " "), key.WithHelp("enter/space", "toggle done")),
		Add:      key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add")),
		Edit:     key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
		Delete:   key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "delete")),
		Priority: key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "cycle priority")),
		Due:      key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "due date")),
		Tags:     key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "tags")),
		Repeat:   key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "cycle repeat")),
		HideDone: key.NewBinding(key.WithKeys("h"), key.WithHelp("h", "hide done")),
		Filter:   key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search/filter")),
		Help:     key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:     key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
		Confirm:  key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "save")),
		Cancel:   key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
	}
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Toggle, k.Add, k.Edit, k.Filter, k.Priority, k.Due, k.Tags, k.Repeat, k.HideDone, k.Delete, k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Toggle},
		{k.Add, k.Edit, k.Delete},
		{k.Priority, k.Due, k.Tags, k.Repeat},
		{k.Filter, k.HideDone, k.Help, k.Quit},
	}
}

// Model ------------------------------------------------------------------

type uiMode int

const (
	modeList uiMode = iota
	modeAdd
	modeEdit
	modeDue
	modeTags
	modeFilter
	modeConfirmDelete
)

type model struct {
	store  *Store
	tasks  []Task
	cursor int

	hideCompleted bool
	filterQuery   string

	mode   uiMode
	input  textinput.Model
	editID int

	confirmID   int
	confirmText string

	status  string
	isError bool

	width, height int
	keys          keyMap
	help          help.Model
}

func newModel(store *Store) model {
	ti := textinput.New()
	ti.Placeholder = "Task text +tag..."
	ti.CharLimit = 200
	ti.PlaceholderStyle = subtleStyle

	m := model{
		store: store,
		input: ti,
		keys:  newKeyMap(),
		help:  newHelp(),
	}
	m.refresh()
	return m
}

// newHelp returns a help bar restyled for contrast; the bubbles defaults are
// dim grays that are hard to read on most backgrounds.
func newHelp() help.Model {
	h := help.New()
	keyStyle := lipgloss.NewStyle().Foreground(colorHelpKey).Bold(true)
	sepStyle := lipgloss.NewStyle().Foreground(colorDone)
	h.Styles.ShortKey = keyStyle
	h.Styles.FullKey = keyStyle
	h.Styles.ShortDesc = subtleStyle
	h.Styles.FullDesc = subtleStyle
	h.Styles.ShortSeparator = sepStyle
	h.Styles.FullSeparator = sepStyle
	h.Styles.Ellipsis = sepStyle
	return h
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.Width = msg.Width
		return m, nil

	case tea.KeyMsg:
		// ctrl+c always quits, even mid-input where q would just be typed.
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.mode {
		case modeConfirmDelete:
			switch msg.String() {
			case "y", "Y":
				m.confirmDelete()
			case "n", "N", "esc":
				m.cancelDelete()
			}
			return m, nil

		case modeList:
			switch {
			case key.Matches(msg, m.keys.Quit):
				return m, tea.Quit
			case key.Matches(msg, m.keys.Up):
				m.moveCursor(-1)
			case key.Matches(msg, m.keys.Down):
				m.moveCursor(1)
			case key.Matches(msg, m.keys.Toggle):
				m.toggleDone()
			case key.Matches(msg, m.keys.Add):
				m.startAdd()
			case key.Matches(msg, m.keys.Edit):
				m.startEdit()
			case key.Matches(msg, m.keys.Priority):
				m.cyclePriority()
			case key.Matches(msg, m.keys.Due):
				m.startDue()
			case key.Matches(msg, m.keys.Tags):
				m.startTags()
			case key.Matches(msg, m.keys.Repeat):
				m.cycleRepeat()
			case key.Matches(msg, m.keys.HideDone):
				m.toggleHideCompleted()
			case key.Matches(msg, m.keys.Filter):
				m.startFilter()
			case key.Matches(msg, m.keys.Delete):
				m.startDeleteConfirm()
			case key.Matches(msg, m.keys.Help):
				m.help.ShowAll = !m.help.ShowAll
			}
			return m, nil

		default: // modeAdd, modeEdit, modeDue, modeTags: text input
			switch {
			case key.Matches(msg, m.keys.Confirm):
				m.submitInput()
				return m, nil
			case key.Matches(msg, m.keys.Cancel):
				m.mode = modeList
				m.input.Reset()
				m.input.Blur()
				return m, nil
			default:
				var cmd tea.Cmd
				m.input, cmd = m.input.Update(msg)
				return m, cmd
			}
		}
	}
	return m, nil
}

// actions ------------------------------------------------------------------

func (m *model) moveCursor(delta int) {
	if len(m.tasks) == 0 {
		return
	}
	m.cursor += delta
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.tasks) {
		m.cursor = len(m.tasks) - 1
	}
}

// splitTags separates "+tag" tokens from the rest of s, returning the
// remaining words joined by single spaces and the tag names.
func splitTags(s string) (text string, tags []string) {
	var words []string
	for _, tok := range strings.Fields(s) {
		if strings.HasPrefix(tok, "+") && len(tok) > 1 {
			tags = append(tags, tok[1:])
		} else {
			words = append(words, tok)
		}
	}
	return strings.Join(words, " "), tags
}

// parseFilterQuery splits a filter query into a lowercased free-text
// substring to match against task names and a list of tags (from "+tag"
// tokens) that a task must all carry.
func parseFilterQuery(q string) (text string, tags []string) {
	text, tags = splitTags(q)
	return strings.ToLower(text), tags
}

func (m *model) refresh() {
	tasks := sortedTasks(m.store)
	if m.hideCompleted {
		visible := make([]Task, 0, len(tasks))
		for _, t := range tasks {
			if !t.Done {
				visible = append(visible, t)
			}
		}
		tasks = visible
	}
	if m.filterQuery != "" {
		text, tags := parseFilterQuery(m.filterQuery)
		filtered := make([]Task, 0, len(tasks))
		for _, t := range tasks {
			if text != "" && !strings.Contains(strings.ToLower(t.Text), text) {
				continue
			}
			matchesTags := true
			for _, tag := range tags {
				if !t.hasTag(tag) {
					matchesTags = false
					break
				}
			}
			if !matchesTags {
				continue
			}
			filtered = append(filtered, t)
		}
		tasks = filtered
	}
	m.tasks = tasks
	if m.cursor >= len(m.tasks) {
		m.cursor = len(m.tasks) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m *model) toggleHideCompleted() {
	m.hideCompleted = !m.hideCompleted
	m.refresh()
	if m.hideCompleted {
		m.setStatus("Hiding completed tasks")
	} else {
		m.setStatus("Showing completed tasks")
	}
}

func (m *model) toggleDone() {
	if len(m.tasks) == 0 {
		return
	}
	t := m.tasks[m.cursor]
	if t.Done {
		if err := m.store.Reopen(t.ID); err != nil {
			m.setError(err.Error())
			return
		}
		m.setStatus(fmt.Sprintf("Reopened #%d", t.ID))
	} else {
		rescheduled, err := m.store.Complete(t.ID)
		if err != nil {
			m.setError(err.Error())
			return
		}
		if rescheduled {
			m.setStatus(fmt.Sprintf("Rescheduled #%d", t.ID))
		} else {
			m.setStatus(fmt.Sprintf("Completed #%d", t.ID))
		}
	}
	m.refresh()
}

func (m *model) startDeleteConfirm() {
	if len(m.tasks) == 0 {
		return
	}
	t := m.tasks[m.cursor]
	m.mode = modeConfirmDelete
	m.confirmID = t.ID
	m.confirmText = t.Text
}

func (m *model) confirmDelete() {
	if err := m.store.Delete(m.confirmID); err != nil {
		m.setError(err.Error())
	} else {
		m.setStatus(fmt.Sprintf("Deleted #%d", m.confirmID))
	}
	m.mode = modeList
	m.refresh()
}

func (m *model) cancelDelete() {
	m.mode = modeList
}

// priorityCycle gives the next priority in the none -> low -> med -> high
// -> none rotation.
var priorityCycle = map[string]string{
	"":           PriorityLow,
	PriorityLow:  PriorityMed,
	PriorityMed:  PriorityHigh,
	PriorityHigh: "",
}

func (m *model) cyclePriority() {
	if len(m.tasks) == 0 {
		return
	}
	t := m.tasks[m.cursor]
	next := priorityCycle[t.Priority]
	if err := m.store.SetPriority(t.ID, next); err != nil {
		m.setError(err.Error())
		return
	}
	label := next
	if label == "" {
		label = "none"
	}
	m.setStatus(fmt.Sprintf("Priority for #%d: %s", t.ID, label))
	m.refresh()
}

// repeatCycleOrder gives the none -> daily -> weekly -> monthly -> yearly
// -> none rotation.
var repeatCycleOrder = []string{"", RepeatDaily, RepeatWeekly, RepeatMonthly, RepeatYearly}

func nextRepeat(cur string) string {
	for i, r := range repeatCycleOrder {
		if r == cur {
			return repeatCycleOrder[(i+1)%len(repeatCycleOrder)]
		}
	}
	return repeatCycleOrder[0]
}

func (m *model) cycleRepeat() {
	if len(m.tasks) == 0 {
		return
	}
	t := m.tasks[m.cursor]
	next := nextRepeat(t.Repeat)
	if next != "" {
		if _, ok := t.Due(); !ok {
			m.setError("set a due date first (press d)")
			return
		}
	}
	if err := m.store.SetRepeat(t.ID, next); err != nil {
		m.setError(err.Error())
		return
	}
	label := next
	if label == "" {
		label = "none"
	}
	m.setStatus(fmt.Sprintf("Repeat for #%d: %s", t.ID, label))
	m.refresh()
}

func (m *model) startAdd() {
	m.mode = modeAdd
	m.input.SetValue("")
	m.input.Placeholder = "Task text +tag..."
	m.input.Focus()
}

func (m *model) startEdit() {
	if len(m.tasks) == 0 {
		return
	}
	t := m.tasks[m.cursor]
	m.mode = modeEdit
	m.editID = t.ID
	m.input.SetValue(t.Text)
	m.input.CursorEnd()
	m.input.Placeholder = "Task text..."
	m.input.Focus()
}

func (m *model) startDue() {
	if len(m.tasks) == 0 {
		return
	}
	t := m.tasks[m.cursor]
	m.mode = modeDue
	m.editID = t.ID
	m.input.SetValue(t.DueDate)
	m.input.CursorEnd()
	m.input.Placeholder = "today, tomorrow, +3d, friday 2pm, or clear"
	m.input.Focus()
}

func (m *model) startTags() {
	if len(m.tasks) == 0 {
		return
	}
	t := m.tasks[m.cursor]
	m.mode = modeTags
	m.editID = t.ID
	m.input.SetValue("")
	m.input.Placeholder = "+urgent -old"
	m.input.Focus()
}

func (m *model) startFilter() {
	m.mode = modeFilter
	m.input.SetValue(m.filterQuery)
	m.input.CursorEnd()
	m.input.Placeholder = "search text +tag ..."
	m.input.Focus()
}

func (m *model) submitInput() {
	text := strings.TrimSpace(m.input.Value())
	switch m.mode {
	case modeAdd:
		if text == "" {
			m.mode = modeList
			m.input.Blur()
			return
		}
		taskText, tags := splitTags(text)
		if taskText == "" {
			m.setError("task text can't be empty")
			return
		}
		if err := m.store.Add(taskText, "", "", tags, ""); err != nil {
			m.setError(err.Error())
		} else {
			m.setStatus("Added: " + describeAdd(taskText, "", "", "", tags))
		}
	case modeEdit:
		if text == "" {
			m.setError("task text can't be empty")
			return
		}
		if err := m.store.Edit(m.editID, text); err != nil {
			m.setError(err.Error())
		} else {
			m.setStatus(fmt.Sprintf("Updated #%d", m.editID))
		}
	case modeDue:
		if text == "" || strings.EqualFold(text, "clear") {
			hadRepeat := false
			if i, err := m.store.Find(m.editID); err == nil {
				hadRepeat = m.store.Tasks[i].Repeat != ""
			}
			if err := m.store.SetDue(m.editID, ""); err != nil {
				m.setError(err.Error())
			} else if hadRepeat {
				m.setStatus(fmt.Sprintf("Cleared due date and repeat for #%d", m.editID))
			} else {
				m.setStatus(fmt.Sprintf("Cleared due date for #%d", m.editID))
			}
			break
		}
		due, err := parseDueDate(text)
		if err != nil {
			m.setError(err.Error())
			return
		}
		if err := m.store.SetDue(m.editID, due); err != nil {
			m.setError(err.Error())
		} else {
			m.setStatus(fmt.Sprintf("Due date for #%d: %s", m.editID, due))
		}
	case modeTags:
		if text == "" {
			m.mode = modeList
			m.input.Blur()
			return
		}
		var add, remove []string
		for _, tok := range strings.Fields(text) {
			switch {
			case strings.HasPrefix(tok, "+") && len(tok) > 1:
				add = append(add, tok[1:])
			case strings.HasPrefix(tok, "-") && len(tok) > 1:
				remove = append(remove, tok[1:])
			default:
				m.setError(fmt.Sprintf("tags must start with + or -; got %q", tok))
				return
			}
		}
		if err := m.store.UpdateTags(m.editID, add, remove); err != nil {
			m.setError(err.Error())
		} else {
			m.setStatus(fmt.Sprintf("Updated tags for #%d", m.editID))
		}
	case modeFilter:
		m.filterQuery = text
		if text == "" {
			m.setStatus("Filter cleared")
		} else {
			m.setStatus("Filtering: " + text)
		}
	}
	m.mode = modeList
	m.input.Blur()
	m.input.Reset()
	m.refresh()
}

func (m *model) setStatus(s string) {
	m.status = s
	m.isError = false
}

func (m *model) setError(s string) {
	m.status = s
	m.isError = true
}

// rendering ------------------------------------------------------------------

// buildRowFields returns each field of a task row twice: once as plain text
// (used for the selected/done rows, which are styled as a single unit) and
// once pre-styled per field (used for normal rows).
func buildRowFields(t Task) (plain []string, colored []string) {
	checkbox := "[ ]"
	if t.Done {
		checkbox = "[x]"
	}
	plain = append(plain, checkbox)
	colored = append(colored, checkbox)

	id := fmt.Sprintf("#%d", t.ID)
	plain = append(plain, id)
	colored = append(colored, subtleStyle.Render(id))

	plain = append(plain, t.Text)
	colored = append(colored, t.Text)

	if t.Priority != "" {
		p := "!" + t.Priority
		plain = append(plain, p)
		colored = append(colored, priorityStyle(t.Priority).Render(p))
	}
	if t.DueDate != "" {
		due := "(due " + t.DueDate + ")"
		if t.Overdue() {
			due += " OVERDUE"
		}
		plain = append(plain, due)

		style := subtleStyle
		switch {
		case t.Overdue():
			style = overdueStyle
		case dueToday(t):
			style = dueTodayStyle
		}
		colored = append(colored, style.Render(due))
	}
	if t.Repeat != "" {
		r := "~" + t.Repeat
		plain = append(plain, r)
		colored = append(colored, repeatStyle.Render(r))
	}
	for _, tag := range t.Tags {
		tg := "+" + tag
		plain = append(plain, tg)
		colored = append(colored, tagStyle.Render(tg))
	}
	return plain, colored
}

func renderRow(t Task, selected bool) string {
	plain, colored := buildRowFields(t)
	switch {
	case selected:
		return "▸ " + selectedRowStyle.Render(strings.Join(plain, "  "))
	case t.Done:
		return "  " + doneRowStyle.Render(strings.Join(plain, "  "))
	default:
		return "  " + strings.Join(colored, "  ")
	}
}

// visibleRange returns the slice bounds of tasks that fit in listHeight
// rows, keeping the cursor roughly centered once the list is taller than that.
func (m model) visibleRange(listHeight int) (int, int) {
	if listHeight <= 0 || len(m.tasks) <= listHeight {
		return 0, len(m.tasks)
	}
	start := m.cursor - listHeight/2
	if start < 0 {
		start = 0
	}
	end := start + listHeight
	if end > len(m.tasks) {
		end = len(m.tasks)
		start = end - listHeight
		if start < 0 {
			start = 0
		}
	}
	return start, end
}

func (m model) View() string {
	// Stats always reflect the full store, regardless of the hide-completed
	// filter applied to m.tasks.
	var pending, done, overdue int
	for _, t := range m.store.Tasks {
		if t.Done {
			done++
		} else {
			pending++
		}
		if t.Overdue() {
			overdue++
		}
	}

	header := titleStyle.Render(" taskman ") + "  " +
		subtleStyle.Render(fmt.Sprintf("%d pending · %d done · %d overdue", pending, done, overdue))
	if m.hideCompleted {
		header += "  " + subtleStyle.Render("[completed hidden]")
	}
	if m.filterQuery != "" {
		header += "  " + subtleStyle.Render(fmt.Sprintf("[filter: %s]", m.filterQuery))
	}

	footer := m.footerView()

	var b strings.Builder
	b.WriteString(header)
	b.WriteString("\n\n")

	if len(m.tasks) == 0 {
		msg := "No tasks yet. Press 'a' to add one."
		switch {
		case len(m.store.Tasks) == 0:
			// keep default message
		case m.filterQuery != "":
			msg = fmt.Sprintf("No tasks match filter %q. Press '/' to change it.", m.filterQuery)
		case m.hideCompleted:
			msg = "All caught up! Press 'h' to show completed tasks."
		default:
			msg = "No matching tasks."
		}
		b.WriteString(subtleStyle.Render(msg) + "\n")
	} else {
		// Whatever the header and footer don't use goes to the list: minus
		// the blank lines around it and one line for the scroll indicator.
		listHeight := m.height - lipgloss.Height(header) - lipgloss.Height(footer) - 3
		start, end := m.visibleRange(listHeight)
		rowStyle := lipgloss.NewStyle()
		if m.width > 0 {
			// Truncate rather than wrap, so each task takes exactly one line.
			rowStyle = rowStyle.MaxWidth(m.width)
		}
		for i := start; i < end; i++ {
			b.WriteString(rowStyle.Render(renderRow(m.tasks[i], i == m.cursor)))
			b.WriteString("\n")
		}
		if start > 0 || end < len(m.tasks) {
			b.WriteString(subtleStyle.Render(fmt.Sprintf("  (%d/%d)", m.cursor+1, len(m.tasks))) + "\n")
		}
	}
	b.WriteString("\n")
	b.WriteString(footer)
	return b.String()
}

// footerView renders everything below the task list: any input or confirm
// box, the status line, and the help bar.
func (m model) footerView() string {
	var b strings.Builder
	switch m.mode {
	case modeAdd, modeEdit, modeDue, modeTags, modeFilter:
		prompt := "Add task:"
		switch m.mode {
		case modeEdit:
			prompt = "Edit task:"
		case modeDue:
			prompt = "Due date (or 'clear'):"
		case modeTags:
			prompt = "Tags (+add -remove):"
		case modeFilter:
			prompt = "Search text +tag ... (empty clears):"
		}
		box := inputPromptStyle.Render(prompt) + "\n" + m.input.View()
		b.WriteString(inputBoxStyle.Render(box))
		b.WriteString("\n")
	case modeConfirmDelete:
		msg := fmt.Sprintf("Delete #%d %q?", m.confirmID, m.confirmText)
		box := errorStyle.Render(msg) + "\n" + subtleStyle.Render("y = confirm   n/esc = cancel")
		b.WriteString(confirmBoxStyle.Render(box))
		b.WriteString("\n")
	}

	if m.status != "" {
		style := successStyle
		if m.isError {
			style = errorStyle
		}
		b.WriteString(style.Render(m.status))
		b.WriteString("\n")
	}

	b.WriteString(m.help.View(m.keys))
	return b.String()
}

func runTUI(store *Store) {
	p := tea.NewProgram(newModel(store), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error running UI:", err)
		os.Exit(1)
	}
}
