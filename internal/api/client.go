package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://nudge.sh"
	timeout        = 30 * time.Second
)

// Version is set at build time via ldflags.
var Version = "dev"

// Payload represents the data sent to the nudge API.
type Payload struct {
	Output   string
	Stderr   string
	ExitCode *int
	Message  string
	Metadata map[string]string
}

// Response represents the JSON response from the nudge API.
type Response struct {
	OK               bool   `json:"ok"`
	Slug             string `json:"slug"`
	CreditsRemaining int    `json:"credits_remaining"`
	Error            string `json:"error"`
}

// Client sends nudge notifications to the API.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new API client. It respects the NUDGE_API_URL
// environment variable for testing and local development.
func NewClient() *Client {
	base := defaultBaseURL
	if env := os.Getenv("NUDGE_API_URL"); env != "" {
		base = strings.TrimRight(env, "/")
	}
	return &Client{
		baseURL:    base,
		httpClient: &http.Client{Timeout: timeout},
	}
}

// NewClientWithBaseURL creates a client with an explicit base URL.
func NewClientWithBaseURL(baseURL string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: timeout},
	}
}

// Send posts a nudge payload and returns the API response.
func (c *Client) Send(token string, p Payload) (*Response, error) {
	form := url.Values{}

	if p.Output != "" {
		form.Set("output", p.Output)
	}
	if p.Stderr != "" {
		form.Set("stderr", p.Stderr)
	}
	if p.ExitCode != nil {
		form.Set("exit_code", strconv.Itoa(*p.ExitCode))
	}
	if p.Message != "" {
		form.Set("message", p.Message)
	}
	for k, v := range p.Metadata {
		form.Set(k, v)
	}

	req, err := http.NewRequest("POST", c.baseURL+"/nudge", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Nudge-Token", token)
	req.Header.Set("User-Agent", "nudge-cli/"+Version)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	var result Response
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	return &result, nil
}
