package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbletea"
	"github.com/matheus/wrdl/cli/internal/api"
	"github.com/matheus/wrdl/cli/internal/models"
)

type MainMenuModel struct {
	client        *api.Client
	user          models.User
	selectedIndex int
	menuItems     []string
	languages     []models.Language
	currentLang   *models.Language
	error         string
	loading       bool
}

func NewMainMenuModel(client *api.Client, user models.User) MainMenuModel {
	return MainMenuModel{
		client: client,
		user:   user,
		menuItems: []string{
			"📚 Browse Words",
			"➕ Add Word",
			"🌍 Manage Languages",
			"🔍 Search Words",
			"🚪 Logout",
		},
		selectedIndex: 0,
	}
}

type languagesLoadedMsg struct {
	languages []models.Language
}

type languagesLoadErrorMsg struct {
	error error
}

func loadLanguages(client *api.Client) tea.Cmd {
	return func() tea.Msg {
		languages, err := client.GetLanguages()
		if err != nil {
			return languagesLoadErrorMsg{error: err}
		}
		return languagesLoadedMsg{languages: languages}
	}
}

func (m MainMenuModel) Init() tea.Cmd {
	m.loading = true
	return loadLanguages(m.client)
}

func (m MainMenuModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "up", "k":
			if m.selectedIndex > 0 {
				m.selectedIndex--
			}
		case "down", "j":
			if m.selectedIndex < len(m.menuItems)-1 {
				m.selectedIndex++
			}
		case "enter", " ":
			return m.handleSelection()
		}

	case languagesLoadedMsg:
		m.languages = msg.languages
		m.loading = false
		if len(m.languages) > 0 {
			m.currentLang = &m.languages[0]
			for _, lang := range m.languages {
				if lang.IsActive {
					m.currentLang = &lang
					break
				}
			}
		}

	case languagesLoadErrorMsg:
		m.error = msg.error.Error()
		m.loading = false
	}

	return m, nil
}

func (m MainMenuModel) handleSelection() (tea.Model, tea.Cmd) {
	switch m.selectedIndex {
	case 0: // Browse Words
		if m.currentLang != nil {
			wordsModel := NewWordsListModel(m.client, *m.currentLang)
			return wordsModel, wordsModel.Init()
		}
		m.error = "No language selected. Please manage languages first."

	case 1: // Add Word
		if m.currentLang != nil {
			addWordModel := NewAddWordModel(m.client, *m.currentLang)
			return addWordModel, addWordModel.Init()
		}
		m.error = "No language selected. Please manage languages first."

	case 2: // Manage Languages
		langModel := NewLanguagesModel(m.client)
		return langModel, langModel.Init()

	case 3: // Search Words
		if m.currentLang != nil {
			searchModel := NewSearchModel(m.client, *m.currentLang)
			return searchModel, searchModel.Init()
		}
		m.error = "No language selected. Please manage languages first."

	case 4: // Logout
		loginModel := NewLoginModel(m.client)
		return loginModel, loginModel.Init()
	}

	return m, nil
}

func (m MainMenuModel) View() string {
	var view string

	view += renderTitle(fmt.Sprintf("👋 Welcome, %s!", m.user.Email))
	view += "\n"

	if m.loading {
		view += renderInfo("Loading languages...")
		view += "\n"
		return view
	}

	if m.error != "" {
		view += renderError(m.error)
		view += "\n\n"
	}

	if m.currentLang != nil {
		view += renderInfo(fmt.Sprintf("Current Language: %s (%s)", m.currentLang.Name, m.currentLang.Code))
		view += "\n\n"
	} else if len(m.languages) == 0 {
		view += renderWarning("No languages configured. Please add a language first.")
		view += "\n\n"
	}

	view += renderHeader("Main Menu")
	view += "\n\n"

	for i, item := range m.menuItems {
		if i == m.selectedIndex {
			view += renderButton(item, true)
		} else {
			view += renderButton(item, false)
		}
		view += "\n"
	}

	view += "\n"
	view += helpStyle.Render("Use ↑/↓ or j/k to navigate • Enter to select • Ctrl+C to quit")

	return view
}
