// Command gen writes the data files of src/data/generated, which the
// directives and the reference pages read. With no flag, it writes the files
// that come from the Go modules that go.mod pins:
//
//   - schemes.json, the URL schemes of the registry of dburl. The ::schemes
//     and ::databases directives of the pages read it (src/lib/schemes.mjs).
//   - reference-options.json, reference-commands.json,
//     reference-settings.json and reference-environment.json, the options of
//     the command line, the meta commands, the sections of the configuration
//     with their settings, and the variables of the environment, which usql
//     exports. The pages of src/pages/reference/ draw them.
//
// Run it in the root of the repository after go.mod moves to another release
// of usql or dburl:
//
//	go run ./cmd/gen
//
// A test fails when a file differs from what the program makes. See D7.
//
// With -releases, it fetches the releases of usql from the GitHub API and
// writes src/data/generated/releases.json, which the ::releases directive
// reads (src/lib/releases.mjs). Run it after a release of usql:
//
//	go run ./cmd/gen -releases
//
// Only -releases uses the network. It sends the token in GITHUB_TOKEN or
// GH_TOKEN when one is set, so that GitHub allows more requests.
package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xo/dburl"
)

// schemesFile is the file that the program writes with no flag, from the
// repository root.
const schemesFile = "src/data/generated/schemes.json"

func main() {
	out := flag.String("out", "", "the file of the schemes to write (default "+schemesFile+"), or of the releases with -releases (default "+releasesFile+")")
	releases := flag.Bool("releases", false, "fetch the releases of usql from GitHub and write them, in place of the schemes")
	flag.Parse()
	if err := run(context.Background(), *releases, *out); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

// run writes the schemes to out and the files of the reference pages to
// their own paths, or the releases to out when releases is true. An empty
// out is the default file of the schemes or of the releases.
func run(ctx context.Context, releases bool, out string) error {
	if _, err := os.Stat("astro.config.mjs"); err != nil {
		return errors.New("run it in the root of the repository")
	}
	if releases {
		buf, err := generateReleases(ctx)
		if err != nil {
			return err
		}
		return write(cmp.Or(out, releasesFile), buf)
	}
	buf, err := generate()
	if err != nil {
		return err
	}
	if err := write(cmp.Or(out, schemesFile), buf); err != nil {
		return err
	}
	files, err := referenceFiles()
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if err := write(name, files[name]); err != nil {
			return err
		}
	}
	return nil
}

// write writes buf to the file name, and makes its directory.
func write(name string, buf []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return fmt.Errorf("making the directory of %s: %w", name, err)
	}
	if err := os.WriteFile(name, buf, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", name, err)
	}
	return nil
}

// registry is the content of schemes.json.
type registry struct {
	// Dburl is the release of dburl that go.mod pins.
	Dburl   string   `json:"dburl"`
	Schemes []scheme `json:"schemes"`
}

// scheme is one scheme of dburl's registry. The fields have the meaning of
// the fields of dburl.Scheme.
type scheme struct {
	Name    string `json:"name"`
	Desc    string `json:"desc"`
	Dialect string `json:"dialect"`
	// Aliases are the names that open the scheme, other than Name. They hold
	// the short alias that dburl adds, in dburl's order: the shortest first.
	Aliases []string `json:"aliases"`
	// Opaque is true when the rest of the URL is a path, as in sq:books.db.
	Opaque    bool     `json:"opaque"`
	Transport []string `json:"transport"`
	// FileType is true when usql opens a file of this database from its path
	// alone, and with the scheme file:.
	FileType   bool     `json:"file_type"`
	Driver     string   `json:"driver"`
	DriverURL  string   `json:"driver_url"`
	Home       string   `json:"home"`
	CGO        bool     `json:"cgo"`
	Deployment []string `json:"deployment"`
}

// generate returns the content of schemes.json.
func generate() ([]byte, error) {
	version, err := moduleVersion("github.com/xo/dburl")
	if err != nil {
		return nil, err
	}
	fileTypes := dburl.FileTypes()
	var schemes []scheme
	for _, s := range dburl.BaseSchemes() {
		_, aliases := dburl.SchemeNameAndAliases(s.Name)
		schemes = append(schemes, scheme{
			Name:       s.Name,
			Desc:       s.Desc,
			Dialect:    s.Dialect,
			Aliases:    nonNil(aliases),
			Opaque:     s.Opaque,
			Transport:  transports(s.Transport),
			FileType:   slices.Contains(fileTypes, s.Name),
			Driver:     s.GoPackage,
			DriverURL:  s.DriverURL,
			Home:       s.Home,
			CGO:        s.RequiresCGO,
			Deployment: deployments(s.Deployment),
		})
	}
	slices.SortFunc(schemes, func(a, b scheme) int { return strings.Compare(a.Name, b.Name) })
	buf, err := encode(registry{Dburl: version, Schemes: schemes})
	if err != nil {
		return nil, fmt.Errorf("encoding the schemes: %w", err)
	}
	return buf, nil
}

// transports returns the names of the transports of t, as a URL writes
// them after the +.
func transports(t dburl.Transport) []string {
	names := []string{}
	for _, v := range []struct {
		t    dburl.Transport
		name string
	}{
		{dburl.TransportTCP, "tcp"},
		{dburl.TransportUDP, "udp"},
		{dburl.TransportUnix, "unix"},
		{dburl.TransportAny, "any"},
	} {
		if t&v.t != 0 {
			names = append(names, v.name)
		}
	}
	return names
}

// deployments returns the names of the deployment kinds of d.
func deployments(d dburl.Deployment) []string {
	names := []string{}
	for _, v := range []struct {
		d    dburl.Deployment
		name string
	}{
		{dburl.DeploymentEmbedded, "embedded"},
		{dburl.DeploymentServer, "server"},
		{dburl.DeploymentHosted, "hosted"},
	} {
		if d&v.d != 0 {
			names = append(names, v.name)
		}
	}
	return names
}

// nonNil returns s, or an empty slice when s is nil, so that the JSON holds
// [] and not null.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
