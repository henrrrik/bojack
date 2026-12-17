package view

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/henrrrik/bojack/internal/msg"
	"github.com/henrrrik/bojack/internal/runway"
)

// AppTitle names the app on the main menu and in the terminal title.
const AppTitle = "Bojack - Runway Manager"

type menuItem struct {
	title string
	desc  string
	view  msg.ViewID
}

var menuItems = []menuItem{
	{"Apps", "Manage applications", msg.ViewAppList},
	{"Services", "Manage services", msg.ViewServiceList},
	{"Volumes", "Manage volumes", msg.ViewVolumeList},
	{"Domains", "Manage root domains", msg.ViewDomainList},
	{"Policies", "Manage policies", msg.ViewPolicyList},
	{"Regions", "See available regions", msg.ViewRegionList},
	{"Plans", "See available plans", msg.ViewPlanList},
	{"Templates", "See available app templates", msg.ViewTemplateList},
	{"Registries", "See container registries", msg.ViewRegistryList},
	{"SSH Keys", "See deploy SSH keys", msg.ViewSSHKeyList},
	{"API Keys", "See API keys", msg.ViewAPIKeyList},
}

// MainMenuModel is the main menu view.
type MainMenuModel struct {
	cursor int
	width  int
	height int
	// cli is the latest check of the runway CLI, once cliChecked.
	cli        msg.CLIStatusMsg
	cliChecked bool
}

// NewMainMenuModel creates a new main menu model.
func NewMainMenuModel() MainMenuModel {
	return MainMenuModel{}
}

func (m MainMenuModel) Update(teaMsg tea.Msg) (MainMenuModel, tea.Cmd) {
	switch teaMsg := teaMsg.(type) {
	case tea.WindowSizeMsg:
		m.width = teaMsg.Width
		m.height = teaMsg.Height
	case msg.CLIStatusMsg:
		m.cli, m.cliChecked = teaMsg, true
	case tea.KeyPressMsg:
		switch teaMsg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(menuItems)-1 {
				m.cursor++
			}
		case "enter":
			item := menuItems[m.cursor]
			return m, func() tea.Msg {
				return msg.NavigateMsg{View: item.view}
			}
		}
	}
	return m, nil
}

func (m MainMenuModel) View() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(1).
		PaddingLeft(1)

	selectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("205")).
		Bold(true).
		PaddingLeft(2)

	normalStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("252")).
		PaddingLeft(4)

	descStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		PaddingLeft(1).
		MarginTop(1)

	s := titleStyle.Render(AppTitle) + "\n\n"

	for i, item := range menuItems {
		if i == m.cursor {
			s += selectedStyle.Render("> "+item.title) + " " + descStyle.Render(item.desc) + "\n"
		} else {
			s += normalStyle.Render(item.title) + " " + descStyle.Render(item.desc) + "\n"
		}
	}

	if status := m.cliStatus(); status != "" {
		s += "\n" + status + "\n"
	}
	s += "\n" + helpStyle.Render("enter: select | r: check CLI | q: quit")
	return s
}

// FetchCLIStatus returns a command that identifies the runway CLI and, if
// it is there, checks for a session by listing the apps: the one command
// known to be refused without one.
func FetchCLIStatus(ctx context.Context, r runway.Runner) tea.Cmd {
	return func() tea.Msg {
		info, err := r.CLIInfo(ctx)
		status := msg.CLIStatusMsg{Info: info, Err: err}
		if err == nil {
			_, listErr := r.AppList(ctx)
			status.NotLoggedIn = runway.IsNotLoggedIn(listErr)
		}
		return status
	}
}

// cliStatus renders what the CLI check found, or "" before it has finished:
// the CLI's version and path, and anything that needs fixing.
func (m MainMenuModel) cliStatus() string {
	if !m.cliChecked {
		return ""
	}
	line := lipgloss.NewStyle().PaddingLeft(1)
	problem := line.Foreground(lipgloss.Color("196"))
	switch {
	case runway.IsNotInstalled(m.cli.Err):
		return problem.Render("The runway CLI was not found on your PATH. Install it from https://runway.horse, then press r to check again.")
	case m.cli.Err != nil:
		return problem.Render("runway: " + m.cli.Err.Error())
	}
	s := "runway " + m.cli.Info.Version
	if m.cli.Info.Path != "" {
		s += " · " + m.cli.Info.Path
	}
	s = line.Foreground(lipgloss.Color("240")).Render(s)
	if m.cli.NotLoggedIn {
		s += "\n" + line.Foreground(lipgloss.Color("214")).Render("Not logged in to Runway. Run `runway login` in a terminal, then press r to check again.")
	}
	return s
}
