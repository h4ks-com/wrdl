package tui

import (
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/matheus/wrdl/cli/internal/api"
	"github.com/matheus/wrdl/cli/internal/models"
)

type AddWordModel struct {
	form       *huh.Form
	client     *api.Client
	language   models.Language
	error      string
	success    string
	word       string
	definition string
}

func NewAddWordModel(client *api.Client, language models.Language) AddWordModel {
	model := AddWordModel{
		client:   client,
		language: language,
	}

	model.form = huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Word").
				Placeholder("Enter the word...").
				Value(&model.word).
				Validate(func(s string) error {
					if s == "" {
						return huh.ErrValidationFailed
					}
					return nil
				}),
			huh.NewText().
				Title("Definition").
				Placeholder("Enter the definition...").
				Value(&model.definition),
		),
	)

	return model
}

func (m AddWordModel) Init() tea.Cmd {
	return m.form.Init()
}

func (m AddWordModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			// Go back to main menu
			mainMenu := NewMainMenuModel(m.client, models.User{Email: "user"}) // TODO: store user
			return mainMenu, mainMenu.Init()
		}
	}

	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}

	if m.form.State == huh.StateCompleted {
		// Create the word
		req := models.CreateWordRequest{
			LanguageID: m.language.ID,
			Word:       m.word,
			Definition: m.definition,
		}

		_, err := m.client.CreateWord(req)
		if err != nil {
			m.error = err.Error()
			// Reset form for retry
			m.form = huh.NewForm(
				huh.NewGroup(
					huh.NewInput().
						Title("Word").
						Placeholder("Enter the word...").
						Value(&m.word),
					huh.NewText().
						Title("Definition").
						Placeholder("Enter the definition...").
						Value(&m.definition),
				),
			)
			return m, m.form.Init()
		}

		m.success = "Word added successfully!"
		// Reset form for another word
		m.word = ""
		m.definition = ""
		m.form = huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("Word").
					Placeholder("Enter the word...").
					Value(&m.word),
				huh.NewText().
					Title("Definition").
					Placeholder("Enter the definition...").
					Value(&m.definition),
			),
		)
		return m, m.form.Init()
	}

	return m, cmd
}

func (m AddWordModel) View() string {
	var view string

	view += renderTitle("➕ Add New Word")
	view += "\n"
	view += renderInfo("Language: " + m.language.Name + " (" + m.language.Code + ")")
	view += "\n\n"

	if m.error != "" {
		view += renderError(m.error)
		view += "\n\n"
	}

	if m.success != "" {
		view += renderSuccess(m.success)
		view += "\n\n"
	}

	view += m.form.View()
	view += "\n"
	view += helpStyle.Render("Press Esc to go back • Ctrl+C to quit")

	return view
}
