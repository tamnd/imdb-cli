package imdb

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes the imdb package as a kit Domain so a blank import from a
// multi-domain host enables it, exactly as database/sql enables a driver with
// import _ "github.com/lib/pq". The same Domain also builds the standalone
// imdb binary, so the binary and a host share one source of truth.
func init() { kit.Register(Domain{}) }

// Domain is the IMDB driver. It carries no state; the per-run client is built
// by the factory Register hands to kit.
type Domain struct{}

// Info returns the domain scheme, the hostnames a pasted link is matched
// against, and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "imdb",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "imdb",
			Short:  "A command line for IMDb.",
			Long: `A command line for IMDb.

imdb reads public IMDB data over plain HTTPS, shapes it into clean records,
and prints output that pipes into the rest of your tools. No API key, nothing
to run alongside it.`,
			Site: "https://" + Host,
			Repo: "https://github.com/tamnd/imdb-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	// List ops.
	kit.Handle(app, kit.OpMeta{
		Name:    "top",
		Group:   "titles",
		List:    true,
		URIType: "movie",
		Summary: "IMDB Top 250 movies",
	}, topMovies)

	kit.Handle(app, kit.OpMeta{
		Name:    "toptv",
		Group:   "titles",
		List:    true,
		URIType: "show",
		Summary: "IMDB Top 250 TV shows",
	}, topTV)

	kit.Handle(app, kit.OpMeta{
		Name:    "popular",
		Group:   "titles",
		List:    true,
		URIType: "movie",
		Summary: "Most popular movies on IMDB",
	}, popularMovies)

	kit.Handle(app, kit.OpMeta{
		Name:    "search",
		Group:   "titles",
		List:    true,
		URIType: "movie",
		Summary: "Search IMDB titles",
		Args:    []kit.Arg{{Name: "query", Help: "search query"}},
	}, searchTitles)

	// Single op.
	kit.Handle(app, kit.OpMeta{
		Name:     "title",
		Group:    "titles",
		Single:   true,
		URIType:  "title",
		Resolver: true,
		Summary:  "Get IMDB title details by ID or URL",
		Args:     []kit.Arg{{Name: "id", Help: "IMDB title ID or URL (e.g. tt1375666)"}},
	}, getTitle)
}

// newClient builds the Client from the kit-resolved Config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	dcfg := DefaultConfig()
	if cfg.UserAgent != "" {
		dcfg.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		dcfg.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		dcfg.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		dcfg.Timeout = cfg.Timeout
	}
	return NewClient(dcfg), nil
}

// --- input structs ---

type chartIn struct {
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

type searchIn struct {
	Query  string  `kit:"arg"          help:"search query"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

type titleIn struct {
	ID     string  `kit:"arg"    help:"IMDB title ID or URL (e.g. tt1375666)"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func topMovies(ctx context.Context, in chartIn, emit func(Title) error) error {
	titles, err := in.Client.Chart(ctx, "top", in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, t := range titles {
		if err := emit(t); err != nil {
			return err
		}
	}
	return nil
}

func topTV(ctx context.Context, in chartIn, emit func(Title) error) error {
	titles, err := in.Client.Chart(ctx, "toptv", in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, t := range titles {
		if err := emit(t); err != nil {
			return err
		}
	}
	return nil
}

func popularMovies(ctx context.Context, in chartIn, emit func(Title) error) error {
	titles, err := in.Client.Chart(ctx, "popular", in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, t := range titles {
		if err := emit(t); err != nil {
			return err
		}
	}
	return nil
}

func searchTitles(ctx context.Context, in searchIn, emit func(Title) error) error {
	titles, err := in.Client.Search(ctx, in.Query, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, t := range titles {
		if err := emit(t); err != nil {
			return err
		}
	}
	return nil
}

func getTitle(ctx context.Context, in titleIn, emit func(TitleDetail) error) error {
	detail, err := in.Client.TitleByID(ctx, in.ID)
	if err != nil {
		return mapErr(err)
	}
	return emit(detail)
}

// --- Resolver ---

var ttRE = regexp.MustCompile(`(?i)\btt\d+\b`)

// Classify turns any accepted input into the canonical (uriType, id).
func (Domain) Classify(input string) (uriType, id string, err error) {
	input = strings.TrimSpace(input)
	// Try to extract a tt-id from the input.
	id = extractID(input)
	if id == "" {
		// Maybe it IS already a bare id like "top" or "toptv".
		if input == "top" || input == "toptv" || input == "popular" {
			return "chart", input, nil
		}
		return "", "", errs.Usage("unrecognised IMDB reference: %q", input)
	}
	return "title", id, nil
}

// Locate returns the live https URL for a (uriType, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "title", "movie", "show":
		return "https://" + Host + "/title/" + id + "/", nil
	case "chart":
		path, ok := chartPaths[id]
		if !ok {
			return "", errs.Usage("unknown chart %q", id)
		}
		return "https://" + Host + path, nil
	}
	return "", errs.Usage("IMDB has no resource type %q", uriType)
}

// --- helpers ---

func mapErr(err error) error {
	if errors.Is(err, ErrNotFound) {
		return fmt.Errorf("not found: %w", err)
	}
	return err
}
