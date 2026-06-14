package homebrew_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/homebrew-cli/homebrew"
)

const fakeFormulaJSON = `{
  "name": "git",
  "full_name": "git",
  "tap": "homebrew/core",
  "desc": "Distributed revision control system",
  "license": "GPL-2.0-only",
  "homepage": "https://git-scm.com",
  "versions": {"stable": "2.54.0", "head": "HEAD", "bottle": true},
  "urls": {"stable": {"url": "https://mirrors.edge.kernel.org/pub/software/scm/git/git-2.54.0.tar.xz"}},
  "dependencies": ["gettext", "pcre2"],
  "build_dependencies": []
}`

const fakeCaskJSON = `{
  "token": "visual-studio-code",
  "name": ["Visual Studio Code"],
  "desc": "Open-source code editor",
  "homepage": "https://code.visualstudio.com/",
  "version": "1.96.2"
}`

func newTestClient(ts *httptest.Server) *homebrew.Client {
	cfg := homebrew.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return homebrew.NewClient(cfg)
}

func TestFormulaSendsUserAgent(t *testing.T) {
	var gotUA string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = fmt.Fprint(w, fakeFormulaJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, _ = c.Formula(context.Background(), "git")
	if gotUA == "" || gotUA == "Go-http-client/1.1" {
		t.Errorf("unexpected User-Agent: %q", gotUA)
	}
}

func TestFormulaParses(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeFormulaJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	f, err := c.Formula(context.Background(), "git")
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "git" {
		t.Errorf("Name = %q, want git", f.Name)
	}
	if f.Desc != "Distributed revision control system" {
		t.Errorf("Desc = %q", f.Desc)
	}
	if f.Version != "2.54.0" {
		t.Errorf("Version = %q, want 2.54.0", f.Version)
	}
	if f.License != "GPL-2.0-only" {
		t.Errorf("License = %q", f.License)
	}
	if f.Tap != "homebrew/core" {
		t.Errorf("Tap = %q", f.Tap)
	}
	if len(f.Dependencies) != 2 {
		t.Errorf("Dependencies len = %d, want 2", len(f.Dependencies))
	}
	if f.URL != "https://formulae.brew.sh/formula/git" {
		t.Errorf("URL = %q", f.URL)
	}
	if f.Rank != 1 {
		t.Errorf("Rank = %d, want 1", f.Rank)
	}
}

func TestFormulaNotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Formula(context.Background(), "no-such-formula")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error = %q, want it to contain 'not found'", err.Error())
	}
}

func TestFormulaRetriesOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = fmt.Fprint(w, fakeFormulaJSON)
	}))
	defer ts.Close()

	cfg := homebrew.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := homebrew.NewClient(cfg)

	start := time.Now()
	f, err := c.Formula(context.Background(), "git")
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "git" {
		t.Errorf("Name = %q after retries", f.Name)
	}
	if hits < 3 {
		t.Errorf("server saw %d hits, want >= 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestCaskParses(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeCaskJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	cask, err := c.Cask(context.Background(), "visual-studio-code")
	if err != nil {
		t.Fatal(err)
	}
	if cask.Token != "visual-studio-code" {
		t.Errorf("Token = %q", cask.Token)
	}
	if cask.Name != "Visual Studio Code" {
		t.Errorf("Name = %q, want 'Visual Studio Code'", cask.Name)
	}
	if cask.Desc != "Open-source code editor" {
		t.Errorf("Desc = %q", cask.Desc)
	}
	if cask.Version != "1.96.2" {
		t.Errorf("Version = %q", cask.Version)
	}
	if cask.URL != "https://formulae.brew.sh/cask/visual-studio-code" {
		t.Errorf("URL = %q", cask.URL)
	}
	if cask.Rank != 1 {
		t.Errorf("Rank = %d, want 1", cask.Rank)
	}
}
