// Package homebrew is the library behind the homebrew command line:
// the HTTP client and typed data models for the Homebrew formula API at
// formulae.brew.sh.
package homebrew

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// DefaultUserAgent is the User-Agent sent with every request.
const DefaultUserAgent = "Mozilla/5.0 (compatible; homebrew-cli/dev; +https://github.com/tamnd/homebrew-cli)"

// Host is the site this client talks to.
const Host = "formulae.brew.sh"

// Config holds all tunables for a Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://formulae.brew.sh/api",
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
	}
}

// Client talks to formulae.brew.sh over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	last time.Time
}

// NewClient returns a Client using cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// apiFormula mirrors the JSON shape returned by /formula/{name}.json.
type apiFormula struct {
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	Tap      string `json:"tap"`
	Desc     string `json:"desc"`
	License  string `json:"license"`
	Homepage string `json:"homepage"`
	Versions struct {
		Stable string `json:"stable"`
	} `json:"versions"`
	Urls struct {
		Stable struct {
			URL string `json:"url"`
		} `json:"stable"`
	} `json:"urls"`
	Dependencies      []string `json:"dependencies"`
	BuildDependencies []string `json:"build_dependencies"`
}

// apiCask mirrors the JSON shape returned by /cask/{token}.json.
type apiCask struct {
	Token     string   `json:"token"`
	FullToken string   `json:"full_token"`
	Tap       string   `json:"tap"`
	Name      []string `json:"name"`
	Desc      string   `json:"desc"`
	Homepage  string   `json:"homepage"`
	Version   string   `json:"version"`
}

// Formula fetches metadata for a single formula by name.
func (c *Client) Formula(ctx context.Context, name string) (*Formula, error) {
	url := fmt.Sprintf("%s/formula/%s.json", c.cfg.BaseURL, name)
	body, err := c.get(ctx, url)
	if err != nil {
		if isNotFound(err) {
			return nil, fmt.Errorf("formula %q not found", name)
		}
		return nil, err
	}
	var raw apiFormula
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("decode formula: %w", err)
	}
	deps := raw.Dependencies
	if deps == nil {
		deps = []string{}
	}
	return &Formula{
		Rank:         1,
		Name:         raw.Name,
		FullName:     raw.FullName,
		Desc:         raw.Desc,
		License:      raw.License,
		Homepage:     raw.Homepage,
		Version:      raw.Versions.Stable,
		Tap:          raw.Tap,
		Dependencies: deps,
		URL:          "https://formulae.brew.sh/formula/" + raw.Name,
	}, nil
}

// Cask fetches metadata for a single cask by token.
func (c *Client) Cask(ctx context.Context, token string) (*Cask, error) {
	url := fmt.Sprintf("%s/cask/%s.json", c.cfg.BaseURL, token)
	body, err := c.get(ctx, url)
	if err != nil {
		if isNotFound(err) {
			return nil, fmt.Errorf("cask %q not found", token)
		}
		return nil, err
	}
	var raw apiCask
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("decode cask: %w", err)
	}
	name := ""
	if len(raw.Name) > 0 {
		name = raw.Name[0]
	}
	return &Cask{
		Rank:     1,
		Token:    raw.Token,
		Name:     name,
		Desc:     raw.Desc,
		Homepage: raw.Homepage,
		Version:  raw.Version,
		URL:      "https://formulae.brew.sh/cask/" + raw.Token,
	}, nil
}

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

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

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	return min(time.Duration(attempt)*500*time.Millisecond, 5*time.Second)
}

func isNotFound(err error) bool {
	return err != nil && err.Error() == "http 404"
}
