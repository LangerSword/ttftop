// Package client is a read-only HTTP client for a llama.cpp server.
// It only ever issues GET requests to /health, /props and /slots; it never
// triggers inference, so watching a server with ttftop costs nothing.
package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultURL points at the local llama.cpp proxy conventionally used here.
const DefaultURL = "http://127.0.0.1:18095"

// Client talks to one llama.cpp server.
type Client struct {
	base *url.URL
	http *http.Client
}

// New builds a client for base (any llama.cpp server URL).
func New(base string) (*Client, error) {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("invalid server URL %q", base)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("unsupported scheme %q (want http or https)", u.Scheme)
	}
	// A pasted trailing slash would double up against the endpoint paths
	// below; keep any path prefix (a reverse proxy mount) but drop the slash.
	u.Path = strings.TrimRight(u.Path, "/")
	return &Client{
		base: u,
		http: &http.Client{Timeout: 4 * time.Second},
	}, nil
}

// Health is the /health payload.
type Health struct {
	Status string `json:"status"`
}

// Props is the subset of /props ttftop displays.
type Props struct {
	ModelPath  string `json:"model_path"`
	ModelFType string `json:"model_ftype"`
	BuildInfo  string `json:"build_info"`
	TotalSlots int    `json:"total_slots"`
	IsSleeping bool   `json:"is_sleeping"`
}

// NextToken mirrors llama.cpp slot next_token entries.
type NextToken struct {
	HasNextToken bool `json:"has_next_token"`
	HasNewLine   bool `json:"has_new_line"`
	NRemain      int  `json:"n_remain"`
	NDecoded     int  `json:"n_decoded"`
}

// Slot is one inference slot as reported by /slots.
type Slot struct {
	ID                     int         `json:"id"`
	NCtx                   int         `json:"n_ctx"`
	IsProcessing           bool        `json:"is_processing"`
	IDTask                 int         `json:"id_task"`
	NPromptTokens          int         `json:"n_prompt_tokens"`
	NPromptTokensProcessed int         `json:"n_prompt_tokens_processed"`
	NPromptTokensCache     int         `json:"n_prompt_tokens_cache"`
	NextToken              []NextToken `json:"next_token"`
}

// Decoded returns the decoded-token count of the first next_token entry.
func (s Slot) Decoded() int {
	if len(s.NextToken) == 0 {
		return 0
	}
	return s.NextToken[0].NDecoded
}

// KVUsed returns prompt tokens occupying the slot KV cache.
func (s Slot) KVUsed() int { return s.NPromptTokens }

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base.String()+path, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: status %d", path, resp.StatusCode)
	}
	dec := json.NewDecoder(resp.Body)
	if err := dec.Decode(out); err != nil {
		return fmt.Errorf("%s: bad json: %w", path, err)
	}
	return nil
}

// Health fetches /health. A 200 response without a status field (some
// proxies return an error object) is treated as unhealthy.
func (c *Client) Health(ctx context.Context) (Health, error) {
	var h Health
	if err := c.get(ctx, "/health", &h); err != nil {
		return h, err
	}
	if h.Status == "" {
		return h, fmt.Errorf("/health: response has no status")
	}
	return h, nil
}

// Props fetches /props.
func (c *Client) Props(ctx context.Context) (Props, error) {
	var p Props
	err := c.get(ctx, "/props", &p)
	return p, err
}

// Slots fetches /slots.
func (c *Client) Slots(ctx context.Context) ([]Slot, error) {
	var s []Slot
	err := c.get(ctx, "/slots", &s)
	return s, err
}
