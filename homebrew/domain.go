package homebrew

import (
	"context"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes homebrew as a kit Domain: a driver that a multi-domain
// host (ant) enables with a single blank import,
//
//	import _ "github.com/tamnd/homebrew-cli/homebrew"
//
// The init below registers it; the host then dereferences homebrew:// URIs
// by routing to the operations Register installs. The same Domain also builds
// the standalone homebrew binary (see cli.NewApp), so the binary and a host
// share one source of truth.
func init() { kit.Register(Domain{}) }

// Domain is the homebrew driver. It carries no state; the per-run client is
// built by the factory Register hands kit.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against, and
// the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "homebrew",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "homebrew",
			Short:  "Browse Homebrew formula metadata from the command line.",
			Long: `Browse Homebrew formula metadata from the command line.

homebrew reads public Homebrew data over plain HTTPS from formulae.brew.sh,
shapes it into clean records, and prints output that pipes into the rest of
your tools. No API key, nothing to run alongside it.`,
			Site: Host,
			Repo: "https://github.com/tamnd/homebrew-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{Name: "formula", Group: "read", Single: true,
		Summary: "Fetch a formula by name", URIType: "formula", Resolver: true,
		Args: []kit.Arg{{Name: "name", Help: "formula name (e.g. git)"}}}, getFormula)

	kit.Handle(app, kit.OpMeta{Name: "cask", Group: "read", Single: true,
		Summary: "Fetch a cask by token", URIType: "cask", Resolver: true,
		Args: []kit.Arg{{Name: "token", Help: "cask token (e.g. visual-studio-code)"}}}, getCask)
}

// newClient builds the client from the host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- inputs ---

type formulaIn struct {
	Name   string  `kit:"arg" help:"formula name (e.g. git)"`
	Client *Client `kit:"inject"`
}

type caskIn struct {
	Token  string  `kit:"arg" help:"cask token (e.g. visual-studio-code)"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func getFormula(ctx context.Context, in formulaIn, emit func(*Formula) error) error {
	f, err := in.Client.Formula(ctx, in.Name)
	if err != nil {
		return mapErr(err)
	}
	return emit(f)
}

func getCask(ctx context.Context, in caskIn, emit func(*Cask) error) error {
	c, err := in.Client.Cask(ctx, in.Token)
	if err != nil {
		return mapErr(err)
	}
	return emit(c)
}

// --- Resolver ---

// Classify turns any accepted input into (type, id).
func (Domain) Classify(input string) (uriType, id string, err error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", "", errs.Usage("empty homebrew reference")
	}
	return "formula", input, nil
}

// Locate is the inverse: the live https URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "formula":
		return "https://formulae.brew.sh/formula/" + id, nil
	case "cask":
		return "https://formulae.brew.sh/cask/" + id, nil
	}
	return "", errs.Usage("homebrew has no resource type %q", uriType)
}

func mapErr(err error) error {
	return err
}
