package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/matheus/wrdl/cli/internal/api"
	"github.com/matheus/wrdl/cli/internal/models"
)

type LanguagesModel struct {
	client        *api.Client
	languages     []models.Language
	selectedIndex int
	error         string
	success       string
	loading       bool
	viewMode      string // "list", "add"

	// Add language form fields
	langCode string
	langName string
	form     *huh.Form
}

func NewLanguagesModel(client *api.Client) LanguagesModel {
	return LanguagesModel{
		client:   client,
		viewMode: "list",
	}
}

func (m LanguagesModel) Init() tea.Cmd {
	m.loading = true
	return loadLanguages(m.client)
}

func (m LanguagesModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			if m.viewMode == "add" {
				m.viewMode = "list"
				m.success = ""
				m.error = ""
				return m, nil
			}
			// Go back to main menu
			mainMenu := NewMainMenuModel(m.client, models.User{Email: "user"}) // TODO: store user
			return mainMenu, mainMenu.Init()
		case "a":
			if m.viewMode == "list" {
				m.viewMode = "add"
				m.setupAddForm()
				return m, m.form.Init()
			}
		case "up", "k":
			if m.viewMode == "list" && m.selectedIndex > 0 {
				m.selectedIndex--
			}
		case "down", "j":
			if m.viewMode == "list" && m.selectedIndex < len(m.languages)-1 {
				m.selectedIndex++
			}
		case "r":
			if m.viewMode == "list" {
				m.loading = true
				return m, loadLanguages(m.client)
			}
		}

	case languagesLoadedMsg:
		m.languages = msg.languages
		m.loading = false

	case languagesLoadErrorMsg:
		m.error = msg.error.Error()
		m.loading = false
	}

	// Handle form updates when in add mode
	if m.viewMode == "add" && m.form != nil {
		form, cmd := m.form.Update(msg)
		if f, ok := form.(*huh.Form); ok {
			m.form = f
		}

		if m.form.State == huh.StateCompleted {
			// Create the language
			active := true
			req := models.CreateLanguageRequest{
				Code:     m.langCode,
				Name:     m.langName,
				IsActive: &active,
			}

			_, err := m.client.CreateLanguage(req)
			if err != nil {
				m.error = err.Error()
				m.setupAddForm()
				return m, m.form.Init()
			}

			m.success = "Language added successfully!"
			m.viewMode = "list"
			m.loading = true
			return m, loadLanguages(m.client)
		}

		return m, cmd
	}

	return m, nil
}

func (m *LanguagesModel) setupAddForm() {
	m.langCode = ""
	m.langName = ""

	m.form = huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Language Code").
				Placeholder("e.g., en, es, fr").
				Value(&m.langCode).
				Validate(func(s string) error {
					if s == "" {
						return huh.ErrValidationFailed
					}
					return nil
				}),
			huh.NewInput().
				Title("Language Name").
				Placeholder("e.g., English, Spanish, French").
				Value(&m.langName).
				Validate(func(s string) error {
					if s == "" {
						return huh.ErrValidationFailed
					}
					return nil
				}),
		),
	)
}

func (m LanguagesModel) View() string {
	var view string

	view += renderTitle("🌍 Manage Languages")
	view += "\n"

	if m.error != "" {
		view += renderError(m.error)
		view += "\n\n"
	}

	if m.success != "" {
		view += renderSuccess(m.success)
		view += "\n\n"
	}

	switch m.viewMode {
	case "list":
		view += m.renderLanguagesList()
	case "add":
		view += m.renderAddLanguageForm()
	}

	return view
}

func (m LanguagesModel) renderLanguagesList() string {
	var view string

	if m.loading {
		view += renderInfo("Loading languages...")
		view += "\n"
		return view
	}

	view += renderHeader(fmt.Sprintf("Languages (%d total)", len(m.languages)))
	view += "\n\n"

	if len(m.languages) == 0 {
		view += renderWarning("No languages configured.")
		view += "\n\n"
		view += helpStyle.Render("Press 'a' to add a language • Esc to go back")
		return view
	}

	for i, lang := range m.languages {
		selected := i == m.selectedIndex

		status := ""
		if lang.IsActive {
			status = " [ACTIVE]"
		}

		langInfo := fmt.Sprintf("%s (%s)%s", lang.Name, lang.Code, status)

		if selected {
			view += selectedListItemStyle.Render("▶ " + langInfo)
		} else {
			view += listItemStyle.Render("  " + langInfo)
		}
		view += "\n"
	}

	view += "\n"
	view += helpStyle.Render("Use ↑/↓ or j/k to navigate • a to add language • r to refresh • Esc to go back")

	return view
}

func (m LanguagesModel) renderAddLanguageForm() string {
	var view string

	view += renderHeader("Add New Language")
	view += "\n\n"

	if m.form != nil {
		view += m.form.View()
	}

	view += "\n"
	view += helpStyle.Render("Fill in the form and submit • Esc to cancel")

	return view
}
