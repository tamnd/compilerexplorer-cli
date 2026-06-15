// Package compilerexplorer is the library behind the ce command: the HTTP
// client, request shaping, and the typed data models for Compiler Explorer
// (Godbolt). The public REST API is open and requires no authentication.
// Every request must carry Accept: application/json or the server returns HTML.
package compilerexplorer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ErrNotFound is returned when a requested resource (e.g. a compiler id) does
// not exist in the API response.
var ErrNotFound = errors.New("not found")

// Config holds constructor parameters for the client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults for the Godbolt API.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://godbolt.org",
		UserAgent: "compilerexplorer-cli/0.1",
		Rate:      300 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the Compiler Explorer (Godbolt) JSON API.
type Client struct {
	http      *http.Client
	baseURL   string
	userAgent string
	rate      time.Duration
	retries   int
	last      time.Time
}

// NewClient returns a Client configured from cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		http:      &http.Client{Timeout: cfg.Timeout},
		baseURL:   strings.TrimRight(cfg.BaseURL, "/"),
		userAgent: cfg.UserAgent,
		rate:      cfg.Rate,
		retries:   cfg.Retries,
	}
}

// Languages returns all supported programming languages.
func (c *Client) Languages(ctx context.Context) ([]Language, error) {
	var wire []wireLang
	if err := c.getJSON(ctx, c.baseURL+"/api/languages", &wire); err != nil {
		return nil, err
	}
	out := make([]Language, len(wire))
	for i, w := range wire {
		out[i] = wireLangToLanguage(w, i+1)
	}
	return out, nil
}

// Compilers returns compilers, optionally filtered to lang (empty = all).
func (c *Client) Compilers(ctx context.Context, lang string) ([]Compiler, error) {
	u := c.baseURL + "/api/compilers"
	if lang != "" {
		u += "/" + lang
	}
	var wire []wireCompiler
	if err := c.getJSON(ctx, u, &wire); err != nil {
		return nil, err
	}
	out := make([]Compiler, len(wire))
	for i, w := range wire {
		out[i] = wireCompilerToCompiler(w, i+1)
	}
	return out, nil
}

// GetCompiler fetches all compilers and returns the one matching id.
// Returns ErrNotFound if no compiler matches.
func (c *Client) GetCompiler(ctx context.Context, id string) (Compiler, error) {
	compilers, err := c.Compilers(ctx, "")
	if err != nil {
		return Compiler{}, err
	}
	for _, comp := range compilers {
		if comp.ID == id {
			return comp, nil
		}
	}
	return Compiler{}, fmt.Errorf("compiler %q: %w", id, ErrNotFound)
}

// Libraries returns available libraries for the given language.
func (c *Client) Libraries(ctx context.Context, lang string) ([]Library, error) {
	u := c.baseURL + "/api/libraries/" + lang
	var wire []wireLibrary
	if err := c.getJSON(ctx, u, &wire); err != nil {
		return nil, err
	}
	out := make([]Library, len(wire))
	for i, w := range wire {
		out[i] = wireLibraryToLibrary(w, i+1)
	}
	return out, nil
}

// ─── HTTP layer ───────────────────────────────────────────────────────────────

func (c *Client) getJSON(ctx context.Context, rawURL string, v any) error {
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("decode %s: %w", rawURL, err)
	}
	return nil
}

func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	if c.rate <= 0 {
		return
	}
	if wait := c.rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
