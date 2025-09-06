package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbletea"
	"github.com/matheus/wrdl/cli/internal/api"
	"github.com/matheus/wrdl/cli/internal/models"
)

type SearchModel struct {
	client        *api.Client
	language      models.Language
	searchTerm    string
	results       []models.Word
	selectedIndex int
	error         string
	loading       bool
	searched      bool
	viewMode      string // "input", "results", "detail"
}

func NewSearchModel(client *api.Client, language models.Language) SearchModel {
	return SearchModel{
		client:   client,
		language: language,
		viewMode: "input",
	}
}

type searchResultsMsg struct {
	results []models.Word
}

type searchErrorMsg struct {
	error error
}

func performSearch(client *api.Client, languageID uint, term string) tea.Cmd {
	return func() tea.Msg {
		limit := 50
		wordsResp, err := client.GetWords(api.WordFilters{
			LanguageID: &languageID,
			Search:     &term,
			Limit:      &limit,
		})
		if err != nil {
			return searchErrorMsg{error: err}
		}
		return searchResultsMsg{results: wordsResp.Words}
	}
}

func (m SearchModel) Init() tea.Cmd {
	return nil
}

func (m SearchModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			if m.viewMode == "detail" {
				m.viewMode = "results"
				return m, nil
			} else if m.viewMode == "results" {
				m.viewMode = "input"
				m.searched = false
				return m, nil
			}
			// Go back to main menu
			mainMenu := NewMainMenuModel(m.client, models.User{Email: "user"}) // TODO: store user
			return mainMenu, mainMenu.Init()
		case "enter":
			if m.viewMode == "input" && m.searchTerm != "" {
				m.loading = true
				m.viewMode = "results"
				return m, performSearch(m.client, m.language.ID, m.searchTerm)
			} else if m.viewMode == "results" && len(m.results) > 0 {
				m.viewMode = "detail"
			}
		case "up", "k":
			if m.viewMode == "results" && m.selectedIndex > 0 {
				m.selectedIndex--
			}
		case "down", "j":
			if m.viewMode == "results" && m.selectedIndex < len(m.results)-1 {
				m.selectedIndex++
			}
		case "backspace":
			if m.viewMode == "input" && len(m.searchTerm) > 0 {
				m.searchTerm = m.searchTerm[:len(m.searchTerm)-1]
			}
		default:
			if m.viewMode == "input" {
				// Add character to search term
				if len(msg.String()) == 1 {
					m.searchTerm += msg.String()
				}
			}
		}

	case searchResultsMsg:
		m.results = msg.results
		m.loading = false
		m.searched = true
		m.selectedIndex = 0

	case searchErrorMsg:
		m.error = msg.error.Error()
		m.loading = false
		m.searched = true
	}

	return m, nil
}

func (m SearchModel) View() string {
	var view string

	view += renderTitle("🔍 Search Words")
	view += "\n"
	view += renderInfo("Language: " + m.language.Name + " (" + m.language.Code + ")")
	view += "\n\n"

	if m.error != "" {
		view += renderError(m.error)
		view += "\n\n"
	}

	switch m.viewMode {
	case "input":
		view += m.renderSearchInput()
	case "results":
		view += m.renderSearchResults()
	case "detail":
		view += m.renderWordDetail()
	}

	return view
}

func (m SearchModel) renderSearchInput() string {
	var view string

	view += renderHeader("Enter search term:")
	view += "\n\n"

	// Search input
	searchBox := focusedInputStyle.Render(m.searchTerm + "█")
	view += searchBox
	view += "\n\n"

	view += helpStyle.Render("Type to search • Enter to search • Esc to go back")

	return view
}

func (m SearchModel) renderSearchResults() string {
	var view string

	if m.loading {
		view += renderInfo("Searching...")
		view += "\n"
		return view
	}

	if !m.searched {
		return view
	}

	view += renderHeader(fmt.Sprintf("Search results for \"%s\" (%d found)", m.searchTerm, len(m.results)))
	view += "\n\n"

	if len(m.results) == 0 {
		view += renderWarning("No words found matching your search.")
		view += "\n\n"
		view += helpStyle.Render("Press Esc to search again")
		return view
	}

	for i, word := range m.results {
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
	view += helpStyle.Render("Use ↑/↓ or j/k to navigate • Enter to view details • Esc to search again")

	return view
}

func (m SearchModel) renderWordDetail() string {
	if m.selectedIndex >= len(m.results) {
		return renderError("Invalid word selection")
	}

	word := m.results[m.selectedIndex]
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

	view += helpStyle.Render("Press Esc to go back to results")

	return view
}
