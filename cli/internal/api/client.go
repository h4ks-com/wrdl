package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/matheus/wrdl/cli/internal/models"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string
	apiToken   string
}

func NewClient(baseURL string) *Client {
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		apiToken: os.Getenv("WRDL_API_TOKEN"),
	}
}

func (c *Client) SetToken(token string) {
	c.token = token
}

func (c *Client) SetAPIToken(token string) {
	c.apiToken = token
}

func (c *Client) doRequest(method, path string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonData)
	}

	req, err := http.NewRequest(method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// Set authorization header
	if c.apiToken != "" {
		req.Header.Set("Authorization", "Token "+c.apiToken)
	} else if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	return c.httpClient.Do(req)
}

func (c *Client) Login(email, password string) (*models.AuthResponse, error) {
	loginReq := models.LoginRequest{
		Email:    email,
		Password: password,
	}

	resp, err := c.doRequest("POST", "/auth/login", loginReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("login failed with status %d", resp.StatusCode)
	}

	var authResp models.AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	c.SetToken(authResp.Token)
	return &authResp, nil
}

func (c *Client) GetLanguages() ([]models.Language, error) {
	resp, err := c.doRequest("GET", "/languages", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get languages with status %d", resp.StatusCode)
	}

	var langResp models.LanguagesResponse
	if err := json.NewDecoder(resp.Body).Decode(&langResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return langResp.Languages, nil
}

func (c *Client) CreateLanguage(req models.CreateLanguageRequest) (*models.Language, error) {
	resp, err := c.doRequest("POST", "/languages", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("failed to create language with status %d", resp.StatusCode)
	}

	var language models.Language
	if err := json.NewDecoder(resp.Body).Decode(&language); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &language, nil
}

type WordFilters struct {
	LanguageID *uint
	Search     *string
	Sort       *string
	Order      *string
	Limit      *int
	Offset     *int
}

func (c *Client) GetWords(filters WordFilters) (*models.WordsResponse, error) {
	params := url.Values{}
	if filters.LanguageID != nil {
		params.Add("language_id", strconv.FormatUint(uint64(*filters.LanguageID), 10))
	}
	if filters.Search != nil && *filters.Search != "" {
		params.Add("search", *filters.Search)
	}
	if filters.Sort != nil {
		params.Add("sort", *filters.Sort)
	}
	if filters.Order != nil {
		params.Add("order", *filters.Order)
	}
	if filters.Limit != nil {
		params.Add("limit", strconv.Itoa(*filters.Limit))
	}
	if filters.Offset != nil {
		params.Add("offset", strconv.Itoa(*filters.Offset))
	}

	path := "/words"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get words with status %d", resp.StatusCode)
	}

	var wordsResp models.WordsResponse
	if err := json.NewDecoder(resp.Body).Decode(&wordsResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &wordsResp, nil
}

func (c *Client) CreateWord(req models.CreateWordRequest) (*models.Word, error) {
	resp, err := c.doRequest("POST", "/words", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("failed to create word with status %d", resp.StatusCode)
	}

	var word models.Word
	if err := json.NewDecoder(resp.Body).Decode(&word); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &word, nil
}

func (c *Client) DeleteWord(wordID uint) error {
	path := fmt.Sprintf("/words/%d", wordID)
	resp, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to delete word with status %d", resp.StatusCode)
	}

	return nil
}
