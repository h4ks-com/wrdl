package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/matheus/wrdl/cli/internal/api"
)

type LoginModel struct {
	form     *huh.Form
	client   *api.Client
	loggedIn bool
	error    string
	email    string
	password string
}

func NewLoginModel(client *api.Client) LoginModel {
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Email").
				Placeholder("your@email.com").
				Value(&email).
				Validate(func(s string) error {
					if s == "" {
						return fmt.Errorf("email is required")
					}
					return nil
				}),
			huh.NewInput().
				Title("Password").
				Password(true).
				Value(&password).
				Validate(func(s string) error {
					if s == "" {
						return fmt.Errorf("password is required")
					}
					if len(s) < 6 {
						return fmt.Errorf("password must be at least 6 characters")
					}
					return nil
				}),
		),
	)

	return LoginModel{
		form:   form,
		client: client,
	}
}

var (
	email    string
	password string
)

func (m LoginModel) Init() tea.Cmd {
	return m.form.Init()
}

func (m LoginModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		}
	}

	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}

	if m.form.State == huh.StateCompleted {
		// Attempt login
		authResp, err := m.client.Login(email, password)
		if err != nil {
			m.error = err.Error()
			// Reset form to allow retry
			m.form = huh.NewForm(
				huh.NewGroup(
					huh.NewInput().
						Title("Email").
						Placeholder("your@email.com").
						Value(&email),
					huh.NewInput().
						Title("Password").
						Password(true).
						Value(&password),
				),
			)
			return m, m.form.Init()
		}

		m.loggedIn = true
		m.error = ""

		// Switch to main menu
		mainMenu := NewMainMenuModel(m.client, authResp.User)
		return mainMenu, mainMenu.Init()
	}

	return m, cmd
}

func (m LoginModel) View() string {
	var view string

	view += renderTitle("🔐 WRDL - Login")
	view += "\n"

	if m.error != "" {
		view += renderError(m.error)
		view += "\n\n"
	}

	view += m.form.View()
	view += "\n"
	view += helpStyle.Render("Press Ctrl+C to quit")

	return view
}
