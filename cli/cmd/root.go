package cmd

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbletea"
	"github.com/matheus/wrdl/cli/internal/api"
	"github.com/matheus/wrdl/cli/internal/models"
	"github.com/matheus/wrdl/cli/internal/tui"
	"github.com/spf13/cobra"
)

var (
	apiURL   string
	apiToken string
)

var rootCmd = &cobra.Command{
	Use:   "wrdl",
	Short: "WRDL - Vocabulary Memorization CLI",
	Long: `WRDL is a vocabulary memorization tool with a beautiful terminal user interface.

Use this CLI to manage your vocabulary, add words, search through your collection,
and practice your language learning. The CLI connects to your WRDL API server.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Initialize API client
		client := api.NewClient(apiURL)
		if apiToken != "" {
			client.SetAPIToken(apiToken)
		}

		// Start with login screen if no API token
		var initialModel tea.Model
		if apiToken == "" {
			initialModel = tui.NewLoginModel(client)
		} else {
			// Try to get user info or go to main menu
			// For now, just go to main menu
			user := models.User{Email: "API User"}
			initialModel = tui.NewMainMenuModel(client, user)
		}

		// Start the TUI
		p := tea.NewProgram(initialModel, tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			fmt.Printf("Error running TUI: %v\n", err)
			os.Exit(1)
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&apiURL, "api-url", "http://localhost:8080", "WRDL API server URL")
	rootCmd.PersistentFlags().StringVar(&apiToken, "api-token", "", "API token for authentication (can also use WRDL_API_TOKEN env var)")

	// Bind environment variables
	if token := os.Getenv("WRDL_API_TOKEN"); token != "" {
		apiToken = token
	}
	if url := os.Getenv("WRDL_API_URL"); url != "" {
		apiURL = url
	}
}
