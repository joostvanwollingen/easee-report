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

const siteListHeight = 20

var (
	siteTitleStyle        = lipgloss.NewStyle().MarginLeft(2)
	siteItemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	siteSelectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	sitePaginationStyle   = list.DefaultStyles().PaginationStyle.PaddingLeft(4)
	siteHelpStyle         = list.DefaultStyles().HelpStyle.PaddingLeft(4).PaddingBottom(1)
	siteQuitTextStyle     = lipgloss.NewStyle().Margin(1, 0, 2, 4)
)

type siteItem struct {
	site models.Site
}

func (i siteItem) FilterValue() string { return "" }

type siteItemDelegate struct{}

func (d siteItemDelegate) Height() int                             { return 1 }
func (d siteItemDelegate) Spacing() int                            { return 0 }
func (d siteItemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d siteItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(siteItem)
	if !ok {
		return
	}

	str := fmt.Sprintf("%d. %s (ID: %d)", index+1, i.site.Name, i.site.ID)

	fn := siteItemStyle.Render
	if index == m.Index() {
		fn = func(s ...string) string {
			return siteSelectedItemStyle.Render("> " + strings.Join(s, " "))
		}
	}

	fmt.Fprint(w, fn(str))
}

type sitePickerModel struct {
	list     list.Model
	selected *models.Site
	quitting bool
}

func (m sitePickerModel) Init() tea.Cmd {
	return nil
}

func (m sitePickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
			if i, ok := m.list.SelectedItem().(siteItem); ok {
				m.selected = &i.site
			}
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m sitePickerModel) View() string {
	if m.selected != nil {
		return siteQuitTextStyle.Render(fmt.Sprintf("Selected: %s", m.selected.Name))
	}
	if m.quitting {
		return ""
	}
	return "\n" + m.list.View()
}

// PickSite presents an interactive list of sites and returns the chosen one.
func PickSite(sites []models.Site) (*models.Site, error) {
	items := make([]list.Item, len(sites))
	for i, s := range sites {
		items[i] = siteItem{site: s}
	}

	l := list.New(items, siteItemDelegate{}, 50, siteListHeight)
	l.Title = "Select a site"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.Styles.Title = siteTitleStyle
	l.Styles.PaginationStyle = sitePaginationStyle
	l.Styles.HelpStyle = siteHelpStyle

	m := sitePickerModel{list: l}
	p := tea.NewProgram(m)

	finalModel, err := p.Run()
	if err != nil {
		return nil, fmt.Errorf("running site picker: %w", err)
	}

	result := finalModel.(sitePickerModel)
	if result.selected == nil {
		return nil, fmt.Errorf("no site selected")
	}

	return result.selected, nil
}
