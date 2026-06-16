package mathcounts

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes mathcounts as a kit Domain so a multi-domain host (ant)
// can enable it with a single blank import:
//
//	import _ "github.com/tamnd/mathcounts-cli/mathcounts"
//
// The same Domain builds the standalone mathcounts binary (see cli/root.go).
func init() { kit.Register(Domain{}) }

// Domain is the mathcounts driver. It carries no state.
type Domain struct{}

// Info describes the scheme, accepted hostnames, and the binary identity.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "mathcounts",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "mathcounts",
			Short:  "Browse MATHCOUNTS competition data from the command line",
			Long: `mathcounts reads public data from mathcounts.org over plain HTTPS, shapes it
into clean records, and prints output that pipes into the rest of your tools.
No API key, nothing to run alongside it.

Commands:
  list       List past competition resources (filter by --year or --level)
  potw       Show the current Problem of the Week
  export     Export all competitions (optionally by year)
  info       Show aggregate statistics

mathcounts is an independent tool and is not affiliated with MATHCOUNTS Foundation.`,
			Site: Host,
			Repo: "https://github.com/tamnd/mathcounts-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{Name: "list", Group: "read", List: true,
		Summary: "List past competition resources"}, listCompetitions)

	kit.Handle(app, kit.OpMeta{Name: "potw", Group: "read", Single: true,
		Summary: "Show the current Problem of the Week"}, getPOTW)

	kit.Handle(app, kit.OpMeta{Name: "export", Group: "read", List: true,
		Summary: "Export all competitions (optionally by year)"}, exportCompetitions)

	kit.Handle(app, kit.OpMeta{Name: "info", Group: "read", Single: true,
		Summary: "Show aggregate statistics about competitions"}, getInfo)
}

// newClient builds the Client from the kit config.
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

// --- list ---

type listCompetitionsIn struct {
	Year   int     `kit:"flag"        help:"filter by year, e.g. 2023"`
	Level  string  `kit:"flag"        help:"filter by level (chapter, state, national, school)"`
	Limit  int     `kit:"flag,inherit" help:"max results (0 = no limit)"`
	Client *Client `kit:"inject"`
}

func listCompetitions(ctx context.Context, in listCompetitionsIn, emit func(*Competition) error) error {
	items, err := in.Client.List(ctx, in.Year, in.Level, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for i := range items {
		if err := emit(&items[i]); err != nil {
			return err
		}
	}
	return nil
}

// --- potw ---

type getPOTWIn struct {
	Client *Client `kit:"inject"`
}

func getPOTW(ctx context.Context, in getPOTWIn, emit func(*POTW) error) error {
	potw, err := in.Client.POTW(ctx)
	if err != nil {
		return mapErr(err)
	}
	return emit(potw)
}

// --- export ---

type exportCompetitionsIn struct {
	Year   int     `kit:"flag"   help:"export competitions for a specific year (0 = all)"`
	Client *Client `kit:"inject"`
}

func exportCompetitions(ctx context.Context, in exportCompetitionsIn, emit func(*Competition) error) error {
	items, err := in.Client.Export(ctx, in.Year)
	if err != nil {
		return mapErr(err)
	}
	for i := range items {
		if err := emit(&items[i]); err != nil {
			return err
		}
	}
	return nil
}

// --- info ---

type getInfoIn struct {
	Client *Client `kit:"inject"`
}

func getInfo(ctx context.Context, in getInfoIn, emit func(*Info) error) error {
	info, err := in.Client.Info(ctx)
	if err != nil {
		return mapErr(err)
	}
	return emit(&info)
}

// Classify turns a URL or competition reference into (type, id).
func (Domain) Classify(input string) (uriType, id string, err error) {
	input = strings.TrimSpace(input)
	if u, err2 := url.Parse(input); err2 == nil && (u.Scheme == "http" || u.Scheme == "https") {
		path := strings.Trim(u.Path, "/")
		if path != "" {
			return "competition", path, nil
		}
	}
	return "", "", errs.Usage("cannot classify %q: use a mathcounts.org URL", input)
}

// Locate is the inverse of Classify.
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "competition":
		return fmt.Sprintf("https://%s/%s", Host, strings.TrimPrefix(id, "/")), nil
	default:
		return "", errs.Usage("mathcounts has no resource type %q", uriType)
	}
}

// mapErr converts errors to kit error kinds.
func mapErr(err error) error {
	return err
}
