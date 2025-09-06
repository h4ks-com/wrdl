package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbletea"
	"github.com/matheus/wrdl/cli/internal/api"
	"github.com/matheus/wrdl/cli/internal/models"
)

type WordsListModel struct {
	client        *api.Client
	language      models.Language
	words         []models.Word
	selectedIndex int
	error         string
	loading       bool
	viewMode      string // "list" or "detail"
}

func NewWordsListModel(client *api.Client, language models.Language) WordsListModel {
	return WordsListModel{
		client:   client,
		language: language,
		viewMode: "list",
	}
}

type wordsLoadedMsg struct {
	words []models.Word
}

type wordsLoadErrorMsg struct {
	error error
}

func loadWords(client *api.Client, languageID uint) tea.Cmd {
	return func() tea.Msg {
		limit := 20
		wordsResp, err := client.GetWords(api.WordFilters{
			LanguageID: &languageID,
			Limit:      &limit,
		})
		if err != nil {
			return wordsLoadErrorMsg{error: err}
		}
		return wordsLoadedMsg{words: wordsResp.Words}
	}
}

func (m WordsListModel) Init() tea.Cmd {
	m.loading = true
	return loadWords(m.client, m.language.ID)
}

func (m WordsListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc", "q":
			if m.viewMode == "detail" {
				m.viewMode = "list"
				return m, nil
			}
			// Go back to main menu
			mainMenu := NewMainMenuModel(m.client, models.User{Email: "user"}) // TODO: store user
			return mainMenu, mainMenu.Init()
		case "up", "k":
			if m.selectedIndex > 0 {
				m.selectedIndex--
			}
		case "down", "j":
			if m.selectedIndex < len(m.words)-1 {
				m.selectedIndex++
			}
		case "enter", " ":
			if m.viewMode == "list" && len(m.words) > 0 {
				m.viewMode = "detail"
			}
		case "r":
			// Refresh
			m.loading = true
			return m, loadWords(m.client, m.language.ID)
		}

	case wordsLoadedMsg:
		m.words = msg.words
		m.loading = false
		m.selectedIndex = 0

	case wordsLoadErrorMsg:
		m.error = msg.error.Error()
		m.loading = false
	}

	return m, nil
}

func (m WordsListModel) View() string {
	var view string

	view += renderTitle(fmt.Sprintf("📚 Words in %s", m.language.Name))
	view += "\n"

	if m.loading {
		view += renderInfo("Loading words...")
		view += "\n"
		return view
	}

	if m.error != "" {
		view += renderError(m.error)
		view += "\n\n"
	}

	if len(m.words) == 0 {
		view += renderWarning("No words found in this language.")
		view += "\n\n"
		view += helpStyle.Render("Press 'q' to go back to main menu")
		return view
	}

	if m.viewMode == "list" {
		view += m.renderWordsList()
	} else {
		view += m.renderWordDetail()
	}

	return view
}

func (m WordsListModel) renderWordsList() string {
	var view string

	view += renderHeader(fmt.Sprintf("Words (%d total)", len(m.words)))
	view += "\n\n"

	for i, word := range m.words {
		selected := i == m.selectedIndex

		wordInfo := fmt.Sprintf("%-20s - %s", word.Word, word.Definition)
		if len(wordInfo) > 80 {
			wordInfo = wordInfo[:77] + "..."
		}

		if word.SearchCount > 0 {
			wordInfo += fmt.Sprintf(" (searched %d times)", word.SearchCount)
		}

		if selected {
			view += selectedListItemStyle.Render("▶ " + wordInfo)
		} else {
			view += listItemStyle.Render("  " + wordInfo)
		}
		view += "\n"
	}

	view += "\n"
	view += helpStyle.Render("Use ↑/↓ or j/k to navigate • Enter to view details • r to refresh • q to go back")

	return view
}

func (m WordsListModel) renderWordDetail() string {
	if m.selectedIndex >= len(m.words) {
		return renderError("Invalid word selection")
	}

	word := m.words[m.selectedIndex]
	var view string

	view += renderHeader(fmt.Sprintf("Word: %s", word.Word))
	view += "\n\n"

	// Definition
	view += renderCard(fmt.Sprintf("Definition:\n%s", word.Definition), false)
	view += "\n"

	// Metadata
	metadata := fmt.Sprintf("Search Count: %d\nAdded: %s",
		word.SearchCount,
		word.CreatedAt.Format("2006-01-02 15:04"))
	view += renderCard(metadata, false)
	view += "\n"

	// Examples
	if len(word.Examples) > 0 {
		var examples []string
		examples = append(examples, "Examples:")
		for i, example := range word.Examples {
			exampleText := fmt.Sprintf("%d. \"%s\"", i+1, example.Sentence)
			if example.Context != "" {
				exampleText += fmt.Sprintf(" (%s)", example.Context)
			}
			examples = append(examples, exampleText)
		}
		view += renderCard(strings.Join(examples, "\n"), false)
		view += "\n"
	}

	// Translations
	if len(word.Translations) > 0 {
		var translations []string
		translations = append(translations, "Translations:")
		for _, translation := range word.Translations {
			translationText := fmt.Sprintf("• %s: %s", translation.TargetLanguage, translation.Translation)
			if translation.Context != "" {
				translationText += fmt.Sprintf(" (%s)", translation.Context)
			}
			translations = append(translations, translationText)
		}
		view += renderCard(strings.Join(translations, "\n"), false)
		view += "\n"
	}

	view += helpStyle.Render("Press Esc to go back to list")

	return view
}
