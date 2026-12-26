// Package test holds the browser test of the site. It is a module of its
// own, so that chromedp and cdproto stay out of the go.mod of the site.
package test

// TestRecordings builds the site, serves dist/, and opens each page that
// has a recording in a headless Chrome through chromedp. It reads the
// screen of each player from the buffer of ghostty-web, and not from
// pixels. For each recording, it checks the poster, plays the recording to
// its end, and seeks with the keys of the progress bar. It also checks that
// a page loads nothing from another host, logs no error, and follows the
// dark and the light theme. It also starts the demo, which runs usql in the
// browser (W19), on the page /start/try/ and at /demo/, and types into its
// terminal (D11). See testDemo and testFullWindow.
//
// The test builds the site and plays every recording in real time, so it
// runs only when USQL_SITE_BROWSER_TEST is set. It skips when
// no Chrome is found. CONTRIBUTING.md says how to run it.

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	cdplog "github.com/chromedp/cdproto/log"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// The background of the terminal in both themes, from the variable
// --usql-cast-background of src/styles/site.css.
const (
	termBackground   = "#1b1d23"
	screenBackground = "rgb(27, 29, 35)"
)

// findChrome returns the path of Chrome. USQL_SITE_CHROME names Chrome when
// it has another name or is not on the path.
func findChrome() string {
	if p := os.Getenv("USQL_SITE_CHROME"); p != "" {
		return p
	}
	for _, name := range []string{"google-chrome-stable", "google-chrome", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

func TestRecordings(t *testing.T) {
	if os.Getenv("USQL_SITE_BROWSER_TEST") == "" {
		t.Skip("USQL_SITE_BROWSER_TEST is not set")
	}
	chrome := findChrome()
	if chrome == "" {
		t.Skip("no Chrome is on the path, and USQL_SITE_CHROME is not set")
	}
	pages := findPages(t)
	if len(pages) == 0 {
		t.Fatal("no page of src/content/docs has a ::cast directive")
	}
	base := serve(t, buildSite(t))

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Minute)
	defer cancel()
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(chrome),
		chromedp.WindowSize(1280, 900),
	)
	ctx, cancel = chromedp.NewExecAllocator(ctx, opts...)
	defer cancel()
	browser, cancel := chromedp.NewContext(ctx)
	defer cancel()
	// The first run starts the browser, and the subtests open their tabs in
	// it.
	if err := chromedp.Do(browser); err != nil {
		t.Fatal(err)
	}

	t.Run("a page with no recording", func(t *testing.T) {
		p := openTab(t, browser, base)
		p.load("light", "/start/get-help/")
		for _, u := range p.requestURLs() {
			if strings.Contains(u, "ghostty-web") {
				t.Errorf("the page loads %s", u)
			}
		}
		p.checkClean()
	})
	t.Run("the demo", func(t *testing.T) {
		testDemo(openTab(t, browser, base))
	})
	t.Run("the demo in the whole window", func(t *testing.T) {
		testFullWindow(openTab(t, browser, base))
	})
	// The group waits for its subtests, which run at the same time, before
	// the browser closes.
	t.Run("pages", func(t *testing.T) {
		for _, sp := range pages {
			name := strings.Trim(sp.path, "/")
			if name == "" {
				name = "index"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				testPage(t, browser, base, sp)
			})
		}
	})
}

// testPage checks the recordings of one page. When the page has more than
// one, each recording plays in a tab of its own, at the same time and at
// twice the speed.
func testPage(t *testing.T, browser context.Context, base string, sp sitePage) {
	p := openTab(t, browser, base)
	p.load("dark", sp.path)
	names, err := chromedp.Run(p.ctx, chromedp.Evaluate[[]string](
		`[...document.querySelectorAll("figure.usql-cast")].map((f) => f.dataset.cast)`))
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, name := range sp.casts {
		want = append(want, "/casts/"+name+".cast")
	}
	if strings.Join(names, " ") != strings.Join(want, " ") {
		t.Fatalf("the page has the recordings %q, want %q", names, want)
	}
	dark := p.theme()
	p.screenshot("dark")
	posters := make([]string, len(sp.casts))
	for i, name := range sp.casts {
		posters[i] = p.checkPoster(i, name)
	}

	p.load("light", sp.path)
	light := p.theme()
	p.screenshot("light")
	for i, name := range sp.casts {
		if got := p.checkPoster(i, name); got != posters[i] {
			t.Errorf("%s: the poster in the light theme differs from the one in the dark theme:\n%s", name, got)
		}
	}
	for _, th := range []theme{dark, light} {
		if th.Terminal != termBackground || th.Screen != screenBackground {
			t.Errorf("the %s theme: the terminal has the background %s and %s, want %s and %s",
				th.Name, th.Terminal, th.Screen, termBackground, screenBackground)
		}
	}
	if dark.Name != "dark" || light.Name != "light" {
		t.Errorf("the page has the themes %q and %q, want dark and light", dark.Name, light.Name)
	}
	if dark.Controls == light.Controls {
		t.Errorf("the controls have the background %s in both themes", dark.Controls)
	}

	if len(sp.casts) == 1 {
		p.checkPlay(0, sp.casts[0], posters[0])
	} else {
		for i, name := range sp.casts {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				p := openTab(t, browser, base)
				p.load("light", sp.path)
				p.setSpeed(i, "2")
				p.checkPlay(i, name, posters[i])
				p.checkClean()
			})
		}
	}
	// The page must request the recordings and the player, or the check of
	// the requests sees nothing.
	requested := strings.Join(p.requestURLs(), "\n")
	for _, w := range append(want, "/_astro/ghostty-web.") {
		if !strings.Contains(requested, w) {
			t.Errorf("the page does not request %s", w)
		}
	}
	p.checkClean()
}

// checkPoster checks the frame that recording i shows before it plays, and
// returns its screen. The figures name no poster time, so the frame is the
// last one: the shell prompt, after the last line that the script typed.
func (p *tab) checkPoster(i int, name string) string {
	p.t.Helper()
	if s := p.state(i); s != "poster" {
		p.t.Fatalf("%s: the state is %q before play, want poster", name, s)
	}
	screen := p.screen(i)
	lines := strings.Split(strings.TrimRight(screen, "\n"), "\n")
	if last := lines[len(lines)-1]; last != "$" {
		p.t.Errorf("%s: the last line of the poster is %q, want the shell prompt $:\n%s", name, last, screen)
	}
	typed := lastTyped(p.t, name)
	if !strings.Contains(squash(p.text(i)), squash(typed)) {
		p.t.Errorf("%s: the terminal does not hold the last line of the script, %q:\n%s", name, typed, screen)
	}
	return screen
}

// checkPlay plays recording i to its end, and checks that the screen is
// then the poster. The poster is one write of all the output, and the play
// writes it in steps, so the check compares the two paths through the
// player. It then seeks with the keys of the progress bar, and checks the
// buttons.
func (p *tab) checkPlay(i int, name, poster string) {
	p.t.Helper()
	duration := p.number(i, "duration")
	p.click(i, ".usql-cast__toggle")
	p.waitFor(name+" plays", 5*time.Second, fmt.Sprintf(
		`usqlCasts.players[%d].state === "playing" && usqlCasts.players[%d].time > 0.3`, i, i))
	if p.screen(i) == poster {
		p.t.Errorf("%s: the screen does not change when it plays:\n%s", name, poster)
	}
	p.waitFor(name+" ends", time.Duration(duration+30)*time.Second,
		fmt.Sprintf(`usqlCasts.players[%d].state === "ended"`, i))
	if got := p.screen(i); got != poster {
		p.t.Errorf("%s: the last frame after play differs from the poster:\n%s\nwant:\n%s", name, got, poster)
	}
	p.checkImages(i, name)

	progress := fmt.Sprintf(`document.querySelectorAll("figure.usql-cast")[%d].querySelector(".usql-cast__progress")`, i)
	if err := chromedp.Do(p.ctx, chromedp.Focus(chromedp.JSPath(progress)), chromedp.KeyEvent(kb.Home)); err != nil {
		p.t.Fatal(err)
	}
	p.waitFor(name+" seeks to the start", 5*time.Second, fmt.Sprintf(
		`usqlCasts.players[%d].state === "paused" && usqlCasts.players[%d].time === 0`, i, i))
	if got := p.screen(i); got == poster {
		p.t.Errorf("%s: the screen at the start is the last frame", name)
	}
	if err := chromedp.Do(p.ctx, chromedp.KeyEvent(kb.End)); err != nil {
		p.t.Fatal(err)
	}
	p.waitFor(name+" seeks to the end", 5*time.Second, fmt.Sprintf(`usqlCasts.players[%d].state === "ended"`, i))
	if got := p.screen(i); got != poster {
		p.t.Errorf("%s: the screen after a seek to the end differs from the poster:\n%s", name, got)
	}

	// On a busy machine, a short recording can end before the click on
	// pause lands, and a click on an ended recording plays it again. The
	// check then plays from the start and clicks again.
	for try := 1; !p.pauses(i, name); try++ {
		if try == 3 {
			p.t.Fatalf("%s: the recording did not pause after %d clicks. The states are %q", name, try, p.states())
		}
	}
	at := p.number(i, "time")
	time.Sleep(500 * time.Millisecond)
	if now := p.number(i, "time"); now != at {
		p.t.Errorf("%s: the time moves from %v to %v while it is paused", name, at, now)
	}
}

// setSpeed picks a speed in the list of player i, as a reader does.
func (p *tab) setSpeed(i int, speed string) {
	p.t.Helper()
	got, err := chromedp.Run(p.ctx, chromedp.Evaluate[string](fmt.Sprintf(`(() => {
		const list = document.querySelectorAll("figure.usql-cast")[%d].querySelector(".usql-cast__speed");
		list.value = %q;
		list.dispatchEvent(new Event("change"));
		return list.value;
	})()`, i, speed)))
	if err != nil {
		p.t.Fatal(err)
	}
	if got != speed {
		p.t.Fatalf("the list of speeds has the value %q, want %q", got, speed)
	}
}

// pauses plays player i from the start, and clicks pause. It reports false
// when the recording ended before the click, so that the click played it
// again. The test fails when the player still plays 5 seconds after the click,
// because the click was lost.
func (p *tab) pauses(i int, name string) bool {
	p.t.Helper()
	p.click(i, ".usql-cast__restart")
	p.waitFor(name+" plays from the start", 5*time.Second, fmt.Sprintf(
		`usqlCasts.players[%d].state === "playing" && usqlCasts.players[%d].time < 5`, i, i))
	before := p.number(i, "time")
	p.press(i, ".usql-cast__toggle")
	js := fmt.Sprintf(`(() => {
		const pl = usqlCasts.players[%d];
		if (pl.state === "paused") return "paused";
		if (pl.state === "ended" || pl.time < %v) return "late";
		return "";
	})()`, i, before)
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		got, err := chromedp.Run(p.ctx, chromedp.Evaluate[string](js))
		if err != nil {
			p.t.Fatalf("%s pauses: %v", name, err)
		}
		switch got {
		case "paused":
			return true
		case "late":
			return false
		}
	}
	p.t.Fatalf("%s: the click on pause was lost. The states are %q", name, p.states())
	return false
}

// sitePage is a page of the site, and the recordings that its directives
// name, in order.
type sitePage struct {
	path  string
	casts []string
}

var castRE = regexp.MustCompile(`(?m)^::cast\[[^\]\n]*\]\{name="([a-z0-9-]+)"`)

// findPages returns the pages of src/content/docs that have a ::cast
// directive, with the path of each on the site.
func findPages(t *testing.T) []sitePage {
	t.Helper()
	root := filepath.Join("..", "src", "content", "docs")
	var pages []sitePage
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		matches := castRE.FindAllSubmatch(outsideCode(b), -1)
		if len(matches) == 0 {
			return nil
		}
		rel, err := filepath.Rel(root, strings.TrimSuffix(path, ".md"))
		if err != nil {
			return err
		}
		rel = strings.TrimSuffix(filepath.ToSlash(rel), "index")
		sp := sitePage{path: "/" + rel}
		if !strings.HasSuffix(sp.path, "/") {
			sp.path += "/"
		}
		for _, m := range matches {
			sp.casts = append(sp.casts, string(m[1]))
		}
		pages = append(pages, sp)
		return nil
	})
	if err != nil {
		t.Fatalf("reading the pages: %v", err)
	}
	return pages
}

// outsideCode returns the lines of a page that are not in a fenced code
// block. A directive in a code block is an example, and not a recording.
func outsideCode(b []byte) []byte {
	var out []byte
	fence := false
	for line := range bytes.Lines(b) {
		t := bytes.TrimSpace(line)
		if bytes.HasPrefix(t, []byte("```")) || bytes.HasPrefix(t, []byte("~~~")) {
			fence = !fence
			continue
		}
		if !fence {
			out = append(out, line...)
		}
	}
	return out
}

// imageSeq starts the sequence that stands for an image in a recording, which
// cmd/record writes and the player draws (docs/RECORDING.md).
const imageSeq = "\x1b]5379;image;"

// checkImages checks that the player shows each image of recording i, the
// logo and the charts of usql, decoded, inside the screen.
func (p *tab) checkImages(i int, name string) {
	p.t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "public", "casts", name+".cast"))
	if err != nil {
		p.t.Fatalf("reading the recording: %v", err)
	}
	// the recording is JSON, which writes ESC as \u001b
	want := strings.Count(strings.ReplaceAll(string(b), `\u001b`, "\x1b"), imageSeq)
	js := fmt.Sprintf(`(async () => {
		const f = document.querySelectorAll("figure.usql-cast")[%d];
		const imgs = [...f.querySelectorAll(".usql-cast__images img")];
		await Promise.all(imgs.map((img) => img.decode().catch(() => {})));
		return imgs.filter((img) => img.naturalWidth > 0 && img.getBoundingClientRect().width > 0).length;
	})()`, i)
	got, err := chromedp.Run(p.ctx, chromedp.Evaluate[int](js, chromedp.EvalAwaitPromise))
	if err != nil {
		p.t.Fatalf("counting the images: %v", err)
	}
	if got != want {
		p.t.Errorf("%s: the player shows %d images, and the recording has %d", name, got, want)
	}
}

var typeRE = regexp.MustCompile(`(?m)^\s*- type: (.*)$`)

// lastTyped returns the text of the last type step of the script of the
// recording name in recordings/.
func lastTyped(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "recordings", name+".yml"))
	if err != nil {
		t.Fatalf("reading the script: %v", err)
	}
	m := typeRE.FindAllSubmatch(b, -1)
	if len(m) == 0 {
		t.Fatalf("recordings/%s.yml has no type step", name)
	}
	s := strings.TrimSpace(string(m[len(m)-1][1]))
	switch {
	case strings.HasPrefix(s, `"`):
		u, err := strconv.Unquote(s)
		if err != nil {
			t.Fatalf("recordings/%s.yml: reading %s: %v", name, s, err)
		}
		return u
	case strings.HasPrefix(s, "'"):
		return strings.ReplaceAll(strings.Trim(s, "'"), "''", "'")
	}
	return s
}

// squash returns s with no white space, so that a line that the terminal
// wrapped matches the line of the script.
func squash(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
}

// buildSite builds the site with pnpm run build, and returns the folder of
// the build. When USQL_SITE_NO_BUILD is set, it uses dist/ as it is.
func buildSite(t *testing.T) string {
	t.Helper()
	dist := filepath.Join("..", "dist")
	if os.Getenv("USQL_SITE_NO_BUILD") == "" {
		cmd := exec.CommandContext(t.Context(), "pnpm", "--silent", "run", "build")
		cmd.Dir = ".."
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("building the site: %v\n%s", err, out)
		}
	}
	if _, err := os.Stat(filepath.Join(dist, "index.html")); err != nil {
		t.Fatalf("the site is not built: %v", err)
	}
	return dist
}

// serve serves the folder dir, and returns its address. It counts each
// module that it sends whole, in wasmSent.
func serve(t *testing.T, dir string) string {
	t.Helper()
	files := http.FileServer(http.Dir(dir))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if filepath.Ext(r.URL.Path) != ".wasm" {
			files.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/wasm")
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		files.ServeHTTP(sw, r)
		if sw.status == http.StatusOK {
			wasmSent.add(r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// wasmSent counts the modules that serve sent whole, by path. A module that
// the browser had in its cache, and that the server answered with 304, does
// not count.
var wasmSent sentCounts

// sentCounts counts the responses for each path.
type sentCounts struct {
	mu sync.Mutex
	m  map[string]int
}

// add counts one response for path.
func (c *sentCounts) add(path string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = make(map[string]int)
	}
	c.m[path]++
}

// get returns the number of responses for path.
func (c *sentCounts) get(path string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[path]
}

// statusWriter records the status of a response.
type statusWriter struct {
	http.ResponseWriter
	status int
}

// WriteHeader satisfies http.ResponseWriter.
func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// tab is a tab of Chrome, and what it saw.
type tab struct {
	t    *testing.T
	ctx  context.Context
	base string
	path string

	mu       sync.Mutex
	requests []string
	errors   []string
}

// openTab opens a tab in the browser, and records its requests and its
// errors.
func openTab(t *testing.T, browser context.Context, base string) *tab {
	t.Helper()
	ctx, cancel := chromedp.NewContext(browser)
	t.Cleanup(cancel)
	p := &tab{t: t, ctx: ctx, base: base}
	err := chromedp.Listen(ctx, func(ev any) {
		p.mu.Lock()
		defer p.mu.Unlock()
		switch ev := ev.(type) {
		case *network.EventRequestWillBeSent:
			p.requests = append(p.requests, ev.Request.URL)
		case *runtime.EventConsoleAPICalled:
			if ev.Type == runtime.ConsoleAPICalledTypeError {
				var args []string
				for _, a := range ev.Args {
					args = append(args, a.Description+string(a.Value))
				}
				p.errors = append(p.errors, "console.error: "+strings.Join(args, " "))
			}
		case *runtime.EventExceptionThrown:
			d := ev.ExceptionDetails
			msg := d.Text
			if d.Exception != nil {
				msg += " " + d.Exception.Description
			}
			p.errors = append(p.errors, "exception: "+msg)
		case *cdplog.EventEntryAdded:
			if ev.Entry.Level == cdplog.EntryLevelError {
				p.errors = append(p.errors, fmt.Sprintf("log: %s %s", ev.Entry.Text, ev.Entry.URL))
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// load opens the page at path with the color scheme scheme, "dark" or
// "light", and waits until every player has loaded.
func (p *tab) load(scheme, path string) {
	p.t.Helper()
	p.path = path
	err := chromedp.Do(p.ctx,
		chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
			_, err := cdp.Call(ctx, tg, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
				Features: []*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: scheme}},
			})
			return err
		}),
		chromedp.Navigate(p.base+path),
	)
	if err != nil {
		p.t.Fatalf("opening %s: %v", path, err)
	}
	p.waitFor("the players load", 30*time.Second, `(() => {
		const figures = document.querySelectorAll("figure.usql-cast");
		if (figures.length === 0) return document.readyState === "complete";
		return window.usqlCasts !== undefined &&
			usqlCasts.players.length === figures.length &&
			usqlCasts.players.every((p) => p.state !== "loading");
	})()`)
	for i, s := range p.states() {
		if s == "error" {
			p.t.Fatalf("player %d did not load", i)
		}
	}
}

// waitFor waits until the expression js is true.
func (p *tab) waitFor(what string, d time.Duration, js string) {
	p.t.Helper()
	for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		ok, err := chromedp.Run(p.ctx, chromedp.Evaluate[bool](js))
		if err != nil {
			p.t.Fatalf("%s: %v", what, err)
		}
		if ok {
			return
		}
	}
	p.t.Fatalf("%s: it did not happen in %v. The states are %q", what, d, p.states())
}

// states returns the state of each player.
func (p *tab) states() []string {
	p.t.Helper()
	s, err := chromedp.Run(p.ctx, chromedp.Evaluate[[]string](
		`window.usqlCasts ? usqlCasts.players.map((p) => p.state) : []`))
	if err != nil {
		p.t.Fatalf("reading the states: %v", err)
	}
	return s
}

// state returns the state of player i.
func (p *tab) state(i int) string {
	p.t.Helper()
	s, err := chromedp.Run(p.ctx, chromedp.Evaluate[string](fmt.Sprintf(`usqlCasts.players[%d].state`, i)))
	if err != nil {
		p.t.Fatalf("reading the state: %v", err)
	}
	return s
}

// number returns the field, "time" or "duration", of player i.
func (p *tab) number(i int, field string) float64 {
	p.t.Helper()
	n, err := chromedp.Run(p.ctx, chromedp.Evaluate[float64](fmt.Sprintf(`usqlCasts.players[%d].%s`, i, field)))
	if err != nil {
		p.t.Fatalf("reading the %s: %v", field, err)
	}
	return n
}

// bufferJS returns the lines of the buffer of player %d, from line
// %s to the end, with no spaces at the end of a line.
const bufferJS = `(() => {
	const term = usqlCasts.players[%d].term, b = term.buffer.active, out = [];
	for (let i = %s; i < b.length; i++) out.push(b.getLine(i).translateToString(true));
	return out.join("\n");
})()`

// screen returns the text of the rows of the screen of player i.
func (p *tab) screen(i int) string {
	p.t.Helper()
	s, err := chromedp.Run(p.ctx, chromedp.Evaluate[string](fmt.Sprintf(bufferJS, i, "Math.max(0, b.length - term.rows)")))
	if err != nil {
		p.t.Fatalf("reading the screen: %v", err)
	}
	return s
}

// text returns the text of the buffer of player i, with the lines that
// scrolled off the screen.
func (p *tab) text(i int) string {
	p.t.Helper()
	s, err := chromedp.Run(p.ctx, chromedp.Evaluate[string](fmt.Sprintf(bufferJS, i, "0")))
	if err != nil {
		p.t.Fatalf("reading the buffer: %v", err)
	}
	return s
}

// click clicks the control sel of figure i.
func (p *tab) click(i int, sel string) {
	p.t.Helper()
	js := fmt.Sprintf(`document.querySelectorAll("figure.usql-cast")[%d].querySelector(%q)`, i, sel)
	if err := chromedp.Do(p.ctx, chromedp.Click(chromedp.JSPath(js))); err != nil {
		p.t.Fatalf("clicking %s: %v", sel, err)
	}
}

// press clicks an element of figure i as a person does, who holds the button of
// the mouse for a moment. A browser drops the click when the page replaces the
// element under the pointer in that time.
func (p *tab) press(i int, sel string) {
	p.t.Helper()
	at, err := chromedp.Run(p.ctx, chromedp.Evaluate[[]float64](fmt.Sprintf(`(() => {
		const el = document.querySelectorAll("figure.usql-cast")[%d].querySelector(%q);
		el.scrollIntoView({ block: "center", behavior: "instant" });
		const r = el.getBoundingClientRect();
		return [r.x + r.width / 2, r.y + r.height / 2];
	})()`, i, sel)))
	if err != nil {
		p.t.Fatalf("finding %s: %v", sel, err)
	}
	err = chromedp.Do(p.ctx,
		chromedp.MouseEvent(chromedp.MouseMoved, at[0], at[1]),
		chromedp.MouseEvent(chromedp.MousePressed, at[0], at[1], chromedp.ButtonLeft, chromedp.ClickCount(1)),
		chromedp.Sleep(150*time.Millisecond),
		chromedp.MouseEvent(chromedp.MouseReleased, at[0], at[1], chromedp.ButtonLeft, chromedp.ClickCount(1)),
	)
	if err != nil {
		p.t.Fatalf("pressing %s: %v", sel, err)
	}
}

// theme is the theme of the page, and the colors of the first player.
type theme struct {
	Name     string `json:"name"`
	Controls string `json:"controls"`
	Screen   string `json:"screen"`
	Terminal string `json:"terminal"`
}

// theme returns the theme of the page.
func (p *tab) theme() theme {
	p.t.Helper()
	th, err := chromedp.Run(p.ctx, chromedp.Evaluate[theme](`(() => {
		const f = document.querySelector("figure.usql-cast");
		return {
			name: document.documentElement.dataset.theme,
			controls: getComputedStyle(f.querySelector(".usql-cast__controls")).backgroundColor,
			screen: getComputedStyle(f.querySelector(".usql-cast__screen")).backgroundColor,
			terminal: usqlCasts.players[0].term.options.theme.background,
		};
	})()`))
	if err != nil {
		p.t.Fatalf("reading the theme: %v", err)
	}
	return th
}

// screenshot writes a picture of the first figure of the page to the folder
// that USQL_SITE_SCREENSHOTS names, when it is set.
func (p *tab) screenshot(scheme string) {
	p.t.Helper()
	dir := os.Getenv("USQL_SITE_SCREENSHOTS")
	if dir == "" {
		return
	}
	b, err := chromedp.Run(p.ctx, chromedp.Screenshot(chromedp.JSPath(`document.querySelector("figure.usql-cast")`)))
	if err != nil {
		p.t.Fatalf("taking a screenshot: %v", err)
	}
	name := strings.ReplaceAll(strings.Trim(p.path, "/"), "/", "-")
	if name == "" {
		name = "index"
	}
	if err := os.WriteFile(filepath.Join(dir, name+"-"+scheme+".png"), b, 0o644); err != nil {
		p.t.Fatal(err)
	}
}

// requestURLs returns the addresses that the tab requested.
func (p *tab) requestURLs() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.requests...)
}

// checkClean checks that the tab requested nothing from another host and
// logged no error.
func (p *tab) checkClean() {
	p.t.Helper()
	own, err := url.Parse(p.base)
	if err != nil {
		p.t.Fatal(err)
	}
	for _, u := range p.requestURLs() {
		r, err := url.Parse(u)
		if err != nil {
			p.t.Errorf("the page requests %q, which is not a URL: %v", u, err)
			continue
		}
		if r.Scheme == "data" || r.Scheme == "blob" {
			continue
		}
		if r.Host != own.Host {
			p.t.Errorf("the page requests %s from another host", u)
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, e := range p.errors {
		p.t.Errorf("the page logs an error: %s", e)
	}
}
