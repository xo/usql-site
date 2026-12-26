// Command highlight colors the code blocks of the site, with the grammars of
// transit and its style onedark (D9). It reads a JSON array of blocks from
// standard input, each with the language of its fence and its text. It
// writes a JSON object to standard output: the colors of the style, and the
// lines of each block as HTML, by the key of the block. It leaves out a
// block of a language that it has no grammar for. scripts/prepare.mjs runs
// it before each build, with every code block of the pages, and writes
// src/data/generated/highlight.json.
//
//	echo '[{"language":"sql","text":"select 1;"}]' | go run .
package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/xo/transit"
	"github.com/xo/transit/grammars/bash"
	jsongrammar "github.com/xo/transit/grammars/json"
	"github.com/xo/transit/grammars/postgres/plpgsql"
	"github.com/xo/transit/grammars/postgres/postgres"
	"github.com/xo/transit/grammars/usql"
	"github.com/xo/transit/inject"
	"github.com/xo/transit/styles"
)

// styleName is the style of transit that colors the code. It is the default
// style of the syntax highlighting of usql.
const styleName = "onedark"

// fences maps the language of a code fence to the name of the grammar that
// colors it. The command leaves out a block of another language, such as
// yaml, and the site shows it with Expressive Code.
var fences = map[string]string{
	"sql":  "usql",
	"sh":   "bash",
	"bash": "bash",
	"json": "json",
}

// Block is a code block of a page.
type Block struct {
	Language string `json:"language"`
	Text     string `json:"text"`
}

// Output is what the command writes.
type Output struct {
	Style  Colors              `json:"style"`
	Blocks map[string][]string `json:"blocks"`
}

// Colors are the colors of the style that the code of the site uses around
// the colored text.
type Colors struct {
	Name       string `json:"name"`
	Foreground string `json:"foreground"`
	Background string `json:"background"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "highlight:", err)
		os.Exit(1)
	}
}

func run() error {
	var blocks []Block
	if err := json.NewDecoder(os.Stdin).Decode(&blocks); err != nil {
		return fmt.Errorf("reading the blocks: %w", err)
	}
	h, err := newHighlighter()
	if err != nil {
		return err
	}
	out := Output{
		Style: Colors{
			Name:       h.style.Name,
			Foreground: hexColor(h.style.Default.Fg),
			Background: hexColor(h.style.Background()),
		},
		Blocks: make(map[string][]string, len(blocks)),
	}
	for _, b := range blocks {
		if _, ok := fences[b.Language]; !ok {
			continue
		}
		lines, err := h.lines(context.Background(), b.Language, []byte(b.Text))
		if err != nil {
			return err
		}
		out.Blocks[Key(b.Language, b.Text)] = lines
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(out); err != nil {
		return fmt.Errorf("writing the output: %w", err)
	}
	return nil
}

// Key returns the key of a block in the output: the language of its fence, a
// colon, and the SHA-256 of its text in hex. src/lib/highlight.mjs computes
// the same key.
func Key(language, text string) string {
	sum := sha256.Sum256([]byte(text))
	return language + ":" + hex.EncodeToString(sum[:])
}

// grammar is a grammar of transit, with its queries.
type grammar struct {
	// config holds the language and its injection query.
	config *inject.Config
	// query is the highlight query.
	query *transit.Query
}

// newGrammar compiles the queries of a grammar. A grammar with no injection
// file gets an empty injection query, so that nothing is injected in it.
func newGrammar(name string, language *transit.Language, queries fs.FS, injections bool) (*grammar, error) {
	text, err := fs.ReadFile(queries, "queries/highlights.scm")
	if err != nil {
		return nil, fmt.Errorf("reading the highlight query of %s: %w", name, err)
	}
	query, err := transit.NewQuery(language, string(text))
	if err != nil {
		return nil, fmt.Errorf("compiling the highlight query of %s: %w", name, err)
	}
	var injection []byte
	if injections {
		if injection, err = fs.ReadFile(queries, "queries/injections.scm"); err != nil {
			return nil, fmt.Errorf("reading the injection query of %s: %w", name, err)
		}
	}
	config, err := inject.NewConfig(language, name, string(injection))
	if err != nil {
		return nil, fmt.Errorf("making the configuration of %s: %w", name, err)
	}
	return &grammar{config: config, query: query}, nil
}

// highlighter holds the grammars, the parser and the style, which cost more
// to make than to use.
type highlighter struct {
	// grammars holds each grammar by the name that a code fence or an
	// injection query gives.
	grammars map[string]*grammar
	parser   *transit.Parser
	cursor   *transit.QueryCursor
	style    *styles.Style
}

func newHighlighter() (*highlighter, error) {
	style, ok := styles.Get(styleName)
	if !ok {
		return nil, fmt.Errorf("transit has no style %s", styleName)
	}
	h := &highlighter{
		grammars: make(map[string]*grammar),
		parser:   transit.NewParser(),
		cursor:   transit.NewQueryCursor(),
		style:    style,
	}
	// The input of usql holds meta commands, SQL statements and shell
	// commands. Its injection query gives a statement to the language sql
	// and a shell command to the language bash. With no connection, usql
	// parses SQL with the grammar of PostgreSQL, as psql does, and so does
	// the site. The injection query of PostgreSQL gives the body of a function
	// to the language plpgsql or postgres, and the one of PL/pgSQL gives its
	// statements to postgres.
	for _, g := range []struct {
		name       string
		language   *transit.Language
		queries    fs.FS
		injections bool
	}{
		{"usql", usql.Language(), usql.Queries, true},
		{"postgres", postgres.Language(), postgres.Queries, true},
		{"plpgsql", plpgsql.Language(), plpgsql.Queries, true},
		{"bash", bash.Language(), bash.Queries, false},
		{"json", jsongrammar.Language(), jsongrammar.Queries, false},
	} {
		gr, err := newGrammar(g.name, g.language, g.queries, g.injections)
		if err != nil {
			return nil, err
		}
		h.grammars[g.name] = gr
	}
	h.grammars["sql"] = h.grammars["postgres"]
	return h, nil
}

// lookup returns the configuration of an injected language, for
// inject.Config.Layers. A language that the site has no grammar for is not
// injected, and keeps the colors of its parent.
func (h *highlighter) lookup(name string) (*inject.Config, bool) {
	g, ok := h.grammars[name]
	if !ok {
		return nil, false
	}
	return g.config, true
}

// lines returns the lines of a code block as HTML. Each colored part is a
// span with the color of its capture.
func (h *highlighter) lines(ctx context.Context, language string, src []byte) ([]string, error) {
	g, ok := h.grammars[fences[language]]
	if !ok {
		return nil, fmt.Errorf("no grammar colors the language %q", language)
	}
	layers, err := g.config.Layers(ctx, h.parser, src, h.lookup, inject.WithReplacer(placeholder), inject.WithOffset())
	if err != nil {
		return nil, fmt.Errorf("parsing a block of %s: %w", language, err)
	}
	css := make([]string, len(src))
	// A layer paints over the layer that holds it, as in usql.
	slices.SortStableFunc(layers, func(a, b inject.Layer) int {
		return cmp.Compare(a.Depth, b.Depth)
	})
	for _, l := range layers {
		lg, ok := h.grammars[l.Name]
		if !ok {
			continue
		}
		if l.Depth > 1 {
			// The code in a string of SQL loses the color of the string, and
			// the quotes keep it.
			for _, r := range l.Ranges {
				clear(css[min(r.StartByte, len(css)):min(r.EndByte, len(css))])
			}
		}
		h.paint(ctx, lg, l.Tree.RootNode(), l.Text, css)
	}
	return split(src, css), nil
}

// paint runs the highlight query of g on the tree of root, and writes the
// CSS of the color of each byte that a capture covers to css. The innermost
// capture wins, and of two patterns that capture one node the last wins, as
// in usql. A name that starts with an underscore belongs to a predicate and
// is not a highlight.
func (h *highlighter) paint(ctx context.Context, g *grammar, root transit.Node, src []byte, css []string) {
	names := g.query.CaptureNames()
	language := root.Language().Name()
	h.cursor.SetByteRange(root.StartByte(), root.EndByte())
	for m, i := range h.cursor.Captures(ctx, g.query, root, src) {
		c := m.Captures[i]
		name := names[c.Index]
		if strings.HasPrefix(name, "_") {
			continue
		}
		s := h.css(name, language)
		for b := c.Node.StartByte(); b < c.Node.EndByte() && b < len(css); b++ {
			css[b] = s
		}
	}
}

// css returns the CSS of the color of a capture in a language, or "" when it
// has the default color. An entry of the style for the language, such as
// keyword.sql, wins over the entry for the capture alone.
func (h *highlighter) css(capture, language string) string {
	e := h.style.LookupLanguage(capture, language)
	var parts []string
	if fg := hexColor(e.Fg); fg != "" && fg != hexColor(h.style.Default.Fg) {
		parts = append(parts, "color:"+fg)
	}
	if e.Bold {
		parts = append(parts, "font-weight:bold")
	}
	if e.Italic {
		parts = append(parts, "font-style:italic")
	}
	return strings.Join(parts, ";")
}

// split returns src as lines of HTML. Each run of bytes with the same CSS is
// a span, or plain text for the default color. A run that holds a newline,
// such as a comment of many lines, gives a span on each line.
func split(src []byte, css []string) []string {
	var lines []string
	var b strings.Builder
	for i := 0; i < len(src); {
		j := i + 1
		for j < len(src) && css[j] == css[i] {
			j++
		}
		for k, part := range strings.Split(string(src[i:j]), "\n") {
			if k > 0 {
				lines = append(lines, b.String())
				b.Reset()
			}
			switch {
			case part == "":
			case css[i] == "":
				b.WriteString(html.EscapeString(part))
			default:
				fmt.Fprintf(&b, `<span style="%s">%s</span>`, css[i], html.EscapeString(part))
			}
		}
		i = j
	}
	return append(lines, b.String())
}

// placeholder replaces a variable of usql with a text of the same length that
// a SQL grammar accepts, so that a statement with a variable parses: a name
// for :name, a string for :'name', a quoted name for :"name", and TRUE for
// :{?name}. usql does the same in its highlighter.
func placeholder(_ string, n transit.Node, src []byte) ([]byte, bool) {
	if n.Kind() != "variable" {
		return nil, false
	}
	name, ok := n.ChildByFieldName("name")
	if !ok {
		return nil, false
	}
	text := src[n.StartByte():n.EndByte()]
	id := "_" + string(src[name.StartByte():name.EndByte()])
	switch {
	case bytes.HasPrefix(text, []byte(":{?")):
		return append([]byte("TRUE"), bytes.Repeat([]byte(" "), len(text)-4)...), true
	case bytes.HasPrefix(text, []byte(":'")):
		return []byte("'" + id + "'"), true
	case bytes.HasPrefix(text, []byte(`:"`)):
		return []byte(`"` + id + `"`), true
	}
	return []byte(id), true
}

// hexColor returns a color as #rrggbb, or "" when it is not set.
func hexColor(c styles.Color) string {
	if !c.IsSet() {
		return ""
	}
	r, g, b := c.RGB()
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}
