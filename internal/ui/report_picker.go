package ui

import (
	"fmt"
	"io"
	"strings"

	"easee-report/internal/models"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const reportListHeight = 24

var (
	reportTitleStyle        = lipgloss.NewStyle().MarginLeft(2)
	reportItemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	reportSelectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	reportPaginationStyle   = list.DefaultStyles().PaginationStyle.PaddingLeft(4)
	reportHelpStyle         = list.DefaultStyles().HelpStyle.PaddingLeft(4).PaddingBottom(1)
	reportQuitTextStyle     = lipgloss.NewStyle().Margin(1, 0, 2, 4)
)

type reportItem struct {
	report models.ReportType
}

func (i reportItem) FilterValue() string { return "" }

type reportItemDelegate struct{}

func (d reportItemDelegate) Height() int                             { return 1 }
func (d reportItemDelegate) Spacing() int                            { return 0 }
func (d reportItemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d reportItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(reportItem)
	if !ok {
		return
	}

	str := fmt.Sprintf("%d. %s", index+1, i.report.Label())

	fn := reportItemStyle.Render
	if index == m.Index() {
		fn = func(s ...string) string {
			return reportSelectedItemStyle.Render("> " + strings.Join(s, " "))
		}
	}

	fmt.Fprint(w, fn(str))
}

type reportPickerModel struct {
	list     list.Model
	selected *models.ReportType
	quitting bool
}

func (m reportPickerModel) Init() tea.Cmd {
	return nil
}

func (m reportPickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
			if i, ok := m.list.SelectedItem().(reportItem); ok {
				m.selected = &i.report
			}
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m reportPickerModel) View() string {
	if m.selected != nil {
		return reportQuitTextStyle.Render(fmt.Sprintf("Selected: %s", m.selected.Label()))
	}
	if m.quitting {
		return ""
	}
	return "\n" + m.list.View()
}

// PickReportType presents an interactive list of report types and returns the chosen one.
func PickReportType() (*models.ReportType, error) {
	items := make([]list.Item, len(models.ReportTypes))
	for i, rt := range models.ReportTypes {
		items[i] = reportItem{report: rt}
	}

	l := list.New(items, reportItemDelegate{}, 40, reportListHeight)
	l.Title = "Select a report type"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.Styles.Title = reportTitleStyle
	l.Styles.PaginationStyle = reportPaginationStyle
	l.Styles.HelpStyle = reportHelpStyle

	m := reportPickerModel{list: l}
	p := tea.NewProgram(m)

	finalModel, err := p.Run()
	if err != nil {
		return nil, fmt.Errorf("running report picker: %w", err)
	}

	result := finalModel.(reportPickerModel)
	if result.selected == nil {
		return nil, fmt.Errorf("no report type selected")
	}

	return result.selected, nil
}
