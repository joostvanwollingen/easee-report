package ui

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// DateRange holds a from and to time.
type DateRange struct {
	From time.Time
	To   time.Time
}

type datePreset struct {
	name string
	from func() time.Time
	to   func() time.Time
}

func getPresets() []datePreset {
	return []datePreset{
		{
			name: "Last week",
			from: func() time.Time {
				now := time.Now()
				weekday := int(now.Weekday())
				if weekday == 0 {
					weekday = 7
				}
				lastMonday := now.AddDate(0, 0, -weekday-6)
				return time.Date(lastMonday.Year(), lastMonday.Month(), lastMonday.Day(), 0, 0, 0, 0, time.Local)
			},
			to: func() time.Time {
				now := time.Now()
				weekday := int(now.Weekday())
				if weekday == 0 {
					weekday = 7
				}
				lastSunday := now.AddDate(0, 0, -weekday)
				return time.Date(lastSunday.Year(), lastSunday.Month(), lastSunday.Day(), 23, 59, 59, 0, time.Local)
			},
		},
		{
			name: "Last month",
			from: func() time.Time {
				now := time.Now()
				firstOfThisMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
				firstOfLastMonth := firstOfThisMonth.AddDate(0, -1, 0)
				return firstOfLastMonth
			},
			to: func() time.Time {
				now := time.Now()
				firstOfThisMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
				lastOfLastMonth := firstOfThisMonth.AddDate(0, 0, -1)
				return time.Date(lastOfLastMonth.Year(), lastOfLastMonth.Month(), lastOfLastMonth.Day(), 23, 59, 59, 0, time.Local)
			},
		},
		{
			name: "Last quarter",
			from: func() time.Time {
				now := time.Now()
				currentQuarter := (int(now.Month()) - 1) / 3
				lastQuarterStart := currentQuarter - 1
				year := now.Year()
				if lastQuarterStart < 0 {
					lastQuarterStart = 3
					year--
				}
				month := time.Month(lastQuarterStart*3 + 1)
				return time.Date(year, month, 1, 0, 0, 0, 0, time.Local)
			},
			to: func() time.Time {
				now := time.Now()
				currentQuarter := (int(now.Month()) - 1) / 3
				lastQuarterStart := currentQuarter - 1
				year := now.Year()
				if lastQuarterStart < 0 {
					lastQuarterStart = 3
					year--
				}
				month := time.Month(lastQuarterStart*3 + 3)
				lastDay := time.Date(year, month+1, 0, 23, 59, 59, 0, time.Local)
				return lastDay
			},
		},
		{
			name: "Last year",
			from: func() time.Time {
				return time.Date(time.Now().Year()-1, 1, 1, 0, 0, 0, 0, time.Local)
			},
			to: func() time.Time {
				return time.Date(time.Now().Year()-1, 12, 31, 23, 59, 59, 0, time.Local)
			},
		},
		{
			name: "Custom range...",
			from: nil,
			to:   nil,
		},
	}
}

// PresetDateRange returns the DateRange for a named preset (e.g. "last-week").
// Returns nil if the name doesn't match a known preset.
func PresetDateRange(name string) *DateRange {
	presets := getPresets()
	for _, p := range presets {
		key := strings.ReplaceAll(strings.ToLower(p.name), " ", "-")
		// Strip trailing "..." from "Custom range..."
		key = strings.TrimSuffix(key, "...")
		if key == name && p.from != nil {
			return &DateRange{From: p.from(), To: p.to()}
		}
	}
	return nil
}

// --- simple list style for preset picker ---

const dateListHeight = 12

var (
	dateTitleStyle        = lipgloss.NewStyle().MarginLeft(2)
	dateItemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	dateSelectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	datePaginationStyle   = list.DefaultStyles().PaginationStyle.PaddingLeft(4)
	dateHelpStyle         = list.DefaultStyles().HelpStyle.PaddingLeft(4).PaddingBottom(1)
	dateQuitTextStyle     = lipgloss.NewStyle().Margin(1, 0, 2, 4)
	dateInputLabelStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	dateErrorStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
)

type presetItem struct {
	preset datePreset
}

func (i presetItem) FilterValue() string { return "" }

type presetItemDelegate struct{}

func (d presetItemDelegate) Height() int                             { return 1 }
func (d presetItemDelegate) Spacing() int                            { return 0 }
func (d presetItemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d presetItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(presetItem)
	if !ok {
		return
	}

	str := fmt.Sprintf("%d. %s", index+1, i.preset.name)

	fn := dateItemStyle.Render
	if index == m.Index() {
		fn = func(s ...string) string {
			return dateSelectedItemStyle.Render("> " + strings.Join(s, " "))
		}
	}

	fmt.Fprint(w, fn(str))
}

// --- date picker model ---

const (
	phasePreset = iota
	phaseFromInput
	phaseToInput
)

type datePickerModel struct {
	phase     int
	list      list.Model
	fromInput textinput.Model
	toInput   textinput.Model
	selected  *DateRange
	err       string
	quitting  bool
}

func newDatePickerModel() datePickerModel {
	presets := getPresets()
	items := make([]list.Item, len(presets))
	for i, p := range presets {
		items[i] = presetItem{preset: p}
	}

	l := list.New(items, presetItemDelegate{}, 40, dateListHeight)
	l.Title = "Select a date range"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.Styles.Title = dateTitleStyle
	l.Styles.PaginationStyle = datePaginationStyle
	l.Styles.HelpStyle = dateHelpStyle

	fi := textinput.New()
	fi.Placeholder = "YYYY-MM-DD"
	fi.CharLimit = 10
	fi.Width = 20

	ti := textinput.New()
	ti.Placeholder = "YYYY-MM-DD"
	ti.CharLimit = 10
	ti.Width = 20

	return datePickerModel{
		phase:     phasePreset,
		list:      l,
		fromInput: fi,
		toInput:   ti,
	}
}

func (m datePickerModel) Init() tea.Cmd {
	return nil
}

func (m datePickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m.phase {
	case phasePreset:
		return m.updatePreset(msg)
	case phaseFromInput:
		return m.updateFromInput(msg)
	case phaseToInput:
		return m.updateToInput(msg)
	}
	return m, nil
}

func (m datePickerModel) updatePreset(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetWidth(msg.Width)
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "enter":
			if item, ok := m.list.SelectedItem().(presetItem); ok {
				if item.preset.from == nil {
					// Custom range
					m.phase = phaseFromInput
					m.fromInput.Focus()
					return m, textinput.Blink
				}
				m.selected = &DateRange{
					From: item.preset.from(),
					To:   item.preset.to(),
				}
				return m, tea.Quit
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m datePickerModel) updateFromInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			val := strings.TrimSpace(m.fromInput.Value())
			_, err := time.Parse("2006-01-02", val)
			if err != nil {
				m.err = "Invalid date format. Use YYYY-MM-DD."
				return m, nil
			}
			m.err = ""
			m.phase = phaseToInput
			m.fromInput.Blur()
			m.toInput.Focus()
			return m, textinput.Blink
		case "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.fromInput, cmd = m.fromInput.Update(msg)
	return m, cmd
}

func (m datePickerModel) updateToInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			fromVal := strings.TrimSpace(m.fromInput.Value())
			toVal := strings.TrimSpace(m.toInput.Value())
			fromDate, _ := time.Parse("2006-01-02", fromVal)
			toDate, err := time.Parse("2006-01-02", toVal)
			if err != nil {
				m.err = "Invalid date format. Use YYYY-MM-DD."
				return m, nil
			}
			m.selected = &DateRange{
				From: time.Date(fromDate.Year(), fromDate.Month(), fromDate.Day(), 0, 0, 0, 0, time.Local),
				To:   time.Date(toDate.Year(), toDate.Month(), toDate.Day(), 23, 59, 59, 0, time.Local),
			}
			return m, tea.Quit
		case "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.toInput, cmd = m.toInput.Update(msg)
	return m, cmd
}

func (m datePickerModel) View() string {
	if m.selected != nil {
		return dateQuitTextStyle.Render(fmt.Sprintf("Selected: %s to %s",
			m.selected.From.Format("2006-01-02"),
			m.selected.To.Format("2006-01-02")))
	}
	if m.quitting {
		return ""
	}

	switch m.phase {
	case phasePreset:
		return "\n" + m.list.View()
	case phaseFromInput:
		s := dateInputLabelStyle.Render("Enter start date (YYYY-MM-DD):") + "\n\n"
		s += m.fromInput.View() + "\n"
		if m.err != "" {
			s += dateErrorStyle.Render(m.err) + "\n"
		}
		s += "\nPress Enter to confirm"
		return s
	case phaseToInput:
		s := dateInputLabelStyle.Render("From: "+m.fromInput.Value()) + "\n"
		s += dateInputLabelStyle.Render("Enter end date (YYYY-MM-DD):") + "\n\n"
		s += m.toInput.View() + "\n"
		if m.err != "" {
			s += dateErrorStyle.Render(m.err) + "\n"
		}
		s += "\nPress Enter to confirm"
		return s
	}

	return ""
}

// PickDateRange presents an interactive date range picker.
func PickDateRange() (*DateRange, error) {
	m := newDatePickerModel()
	p := tea.NewProgram(m)

	finalModel, err := p.Run()
	if err != nil {
		return nil, fmt.Errorf("running date picker: %w", err)
	}

	result := finalModel.(datePickerModel)
	if result.selected == nil {
		return nil, fmt.Errorf("no date range selected")
	}

	return result.selected, nil
}
