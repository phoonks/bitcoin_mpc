package indexer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"taproot-wallet-poc/internal/utxo"
)

// HTTPClient handles communication with Ordinals Indexer API
type HTTPClient struct {
	baseURL      string
	httpClient   *http.Client
	maxRetries   int
	gracefulFail bool // If true, return empty results instead of errors
}

// NewHTTPClient creates a new Ordinals Indexer HTTP client
func NewHTTPClient(baseURL string) *HTTPClient {
	return &HTTPClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second, // Reduced timeout
		},
		maxRetries:   2,    // Reduced retries
		gracefulFail: true, // Enable graceful failure by default
	}
}

// SetGracefulFail enables or disables graceful failure mode
func (c *HTTPClient) SetGracefulFail(enabled bool) {
	c.gracefulFail = enabled
}

// GetInscriptions retrieves inscription data for a specific UTXO
func (c *HTTPClient) GetInscriptions(ctx context.Context, txid string, vout uint32) ([]utxo.Inscription, error) {
	// Try multiple API endpoint formats
	urls := []string{
		fmt.Sprintf("%s/output/%s:%d", c.baseURL, txid, vout),
		fmt.Sprintf("%s/api/output/%s:%d", c.baseURL, txid, vout),
		fmt.Sprintf("%s/v1/inscriptions/output/%s:%d", c.baseURL, txid, vout),
	}

	var lastErr error
	for _, url := range urls {
		inscriptions, err := c.doRequestWithRetry(ctx, url)
		if err == nil {
			return inscriptions, nil
		}
		lastErr = err
	}

	// Graceful failure: return empty inscriptions if API is unavailable
	if c.gracefulFail {
		return []utxo.Inscription{}, nil
	}

	return nil, fmt.Errorf("failed to fetch inscriptions: %w", lastErr)
}

// GetInscriptionsForAddress retrieves all inscriptions for an address
func (c *HTTPClient) GetInscriptionsForAddress(ctx context.Context, address string) (map[string][]utxo.Inscription, error) {
	// Try multiple API endpoint formats
	urls := []string{
		fmt.Sprintf("%s/address/%s/inscriptions", c.baseURL, address),
		fmt.Sprintf("%s/api/address/%s/inscriptions", c.baseURL, address),
		fmt.Sprintf("%s/v1/inscriptions/address/%s", c.baseURL, address),
	}

	var lastErr error
	for _, url := range urls {
		result, err := c.doAddressRequestWithRetry(ctx, url)
		if err == nil {
			return result, nil
		}
		lastErr = err
	}

	// Graceful failure: return empty map if API is unavailable
	if c.gracefulFail {
		return make(map[string][]utxo.Inscription), nil
	}

	return nil, fmt.Errorf("failed to fetch address inscriptions: %w", lastErr)
}

// doRequestWithRetry performs the HTTP request with retry logic
func (c *HTTPClient) doRequestWithRetry(ctx context.Context, url string) ([]utxo.Inscription, error) {
	var lastErr error
	for attempt := 0; attempt < c.maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoff := time.Duration(attempt*attempt) * time.Second
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}

		inscriptions, err := c.doRequest(ctx, url)
		if err == nil {
			return inscriptions, nil
		}
		lastErr = err

		// Don't retry on 404 - it means no inscriptions
		if err.Error() == "not found" {
			return []utxo.Inscription{}, nil
		}
	}

	return nil, lastErr
}

// doAddressRequestWithRetry performs address request with retry logic
func (c *HTTPClient) doAddressRequestWithRetry(ctx context.Context, url string) (map[string][]utxo.Inscription, error) {
	var lastErr error
	for attempt := 0; attempt < c.maxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(attempt*attempt) * time.Second
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}

		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("Accept", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode == http.StatusNotFound {
			resp.Body.Close()
			return make(map[string][]utxo.Inscription), nil
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("status code: %d", resp.StatusCode)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("failed to read response: %w", err)
			continue
		}

		var result map[string][]utxo.Inscription
		if err := json.Unmarshal(body, &result); err != nil {
			lastErr = fmt.Errorf("failed to parse response: %w", err)
			continue
		}

		return result, nil
	}

	return nil, lastErr
}

// doRequest performs the HTTP request and parses the response
func (c *HTTPClient) doRequest(ctx context.Context, url string) ([]utxo.Inscription, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// No inscriptions found for this UTXO
		return []utxo.Inscription{}, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var inscriptions []utxo.Inscription
	if err := json.Unmarshal(body, &inscriptions); err != nil {
		// Try parsing as a single inscription
		var single utxo.Inscription
		if err2 := json.Unmarshal(body, &single); err2 == nil {
			return []utxo.Inscription{single}, nil
		}
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return inscriptions, nil
}
