package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"easee-report/internal/models"
)

const baseURL = "https://api.easee.com/api"

// Client is a thin wrapper around the Easee REST API.
type Client struct {
	httpClient *http.Client
	token      string
}

// NewClient creates a new unauthenticated API client.
func NewClient() *Client {
	return &Client{httpClient: &http.Client{}}
}

// Login authenticates and stores the access token for subsequent requests.
func (c *Client) Login(username, password string) error {
	body, err := json.Marshal(models.LoginRequest{
		UserName: username,
		Password: password,
	})
	if err != nil {
		return fmt.Errorf("marshalling login request: %w", err)
	}

	req, err := http.NewRequest("POST", baseURL+"/accounts/login", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("creating login request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("login failed (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	var loginResp models.LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return fmt.Errorf("decoding login response: %w", err)
	}

	c.token = loginResp.AccessToken
	return nil
}

// GetSites returns the list of sites for the authenticated user.
func (c *Client) GetSites() ([]models.Site, error) {
	req, err := http.NewRequest("GET", baseURL+"/sites", nil)
	if err != nil {
		return nil, fmt.Errorf("creating sites request: %w", err)
	}
	c.setAuthHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sites request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("sites request failed (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	var sites []models.Site
	if err := json.NewDecoder(resp.Body).Decode(&sites); err != nil {
		return nil, fmt.Errorf("decoding sites response: %w", err)
	}

	return sites, nil
}

// DownloadReport downloads a report and returns the response body as a reader.
// The caller is responsible for closing the reader.
func (c *Client) DownloadReport(siteID, reportID int, from, to string) (io.ReadCloser, error) {
	reqURL := fmt.Sprintf("%s/sessions/export/%d/%d/%s/%s",
		baseURL, siteID, reportID,
		url.PathEscape(from), url.PathEscape(to))

	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating download request: %w", err)
	}
	c.setAuthHeaders(req)
	req.Header.Set("Accept", "application/octet-stream")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download request failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("download failed (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	return resp.Body, nil
}

func (c *Client) setAuthHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
}
