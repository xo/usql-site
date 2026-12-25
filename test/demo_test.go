package test

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// The prompts of the demo. hail ends its prompt with "$ ", and usql names
// the database in its prompt, by the absolute path that dburl gives a file
// of the shell.
var (
	shellPrompt     = regexp.MustCompile(`(?m)^hail-[^\n]*\$$`)
	northwindPrompt = regexp.MustCompile(`(?m)^sq:/home/user/northwind\.db=>$`)
	examplesPrompt  = regexp.MustCompile(`(?m)^sq:/home/user/examples\.db=>$`)
	duckdbPrompt    = regexp.MustCompile(`(?m)^dk:/home/user/books\.duckdb=>$`)
)

// demoJS returns the lines of the buffer of the terminal of the demo, with
// no spaces at the end of a line. It leaves out the blank lines at the end,
// which are the rows of the screen that nothing wrote yet. So the text
// before a command is the start of the text after it. The terminal of a
// page of the site is window.usqlTerminal, and that of the packer's page at
// /demo/ is window.hail.
const demoJS = `(() => {
	const term = window.usqlTerminal?.term ?? window.hail?.term;
	if (!term) return "";
	const b = term.buffer.active, out = [];
	for (let i = 0; i < b.length; i++) out.push(b.getLine(i).translateToString(true));
	return out.join("\n").replace(/\n+$/, "");
})()`

// demoZone is the time zone that the tests of the demo give the browser.
// Japan has no summer time, so its name is JST all year.
const demoZone = "Asia/Tokyo"

// demoModules are the modules of the demo: the shell with usql, and the
// module of each driver.
var demoModules = []string{"main.wasm", "sqlite3.wasm", "duckdb.wasm"}

// testDemo opens the page /start/try/, presses the button that starts the
// demo, and types into its terminal as a person does (D11). It runs usql on
// both databases of the demo, and reads each result from the buffer of the
// terminal. It gives Chrome the time zone demoZone, and checks that the
// shell gets it in TZ.
func testDemo(p *tab) {
	p.setDemoZone()
	p.load("dark", "/start/try/")
	// The button is there before anything of the demo loads.
	if state := p.terminalState(); state != "ready" {
		p.t.Fatalf("the terminal is %q before the button is pressed, want ready", state)
	}
	// nothing started the shell yet, so only the prefetch of the page can
	// ask for a module
	for _, file := range demoModules {
		deadline := time.Now().Add(60 * time.Second)
		for wasmSent.get("/demo/"+file) == 0 {
			if time.Now().After(deadline) {
				p.t.Fatalf("the page did not prefetch %s in 60s", file)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	if err := chromedp.Do(p.ctx, chromedp.Click(chromedp.JSPath(`document.querySelector("figure.usql-terminal button")`))); err != nil {
		p.t.Fatalf("pressing the button: %v", err)
	}
	// The browser compiles the module of the demo before the shell starts.
	p.waitDemo("the shell starts", 90*time.Second, 0, shellPrompt)
	if err := chromedp.Do(p.ctx, chromedp.Click(chromedp.JSPath(`document.querySelector(".usql-terminal__screen")`))); err != nil {
		p.t.Fatalf("clicking the terminal: %v", err)
	}

	n := p.checkDemoZone()

	// a path that names no driver opens the file of the shell
	n = p.typeLine("usql northwind.db")
	n = p.waitDemo("usql opens northwind.db", 30*time.Second, n, northwindPrompt)

	n = p.typeLine("select count(*) from orders;")
	p.waitDemo("the query of the orders", 30*time.Second, n, regexp.MustCompile(`(?m)^\s+830\n\(1 row\)$`))

	// \dt lists the tables of northwind.sql and northwind-hr.sql.
	n = p.typeLine(`\dt`)
	p.waitDemo(`\dt`, 30*time.Second, n, regexp.MustCompile(`(?m)^\(17 rows\)$`))

	p.checkPager()
	p.checkCharts()

	n = p.typeLine(`\q`)
	n = p.waitDemo(`\q`, 30*time.Second, n, shellPrompt)

	n = p.typeLine("usql ./examples.db -c 'select title from books order by book_id'")
	out := p.waitDemo("usql -c on examples.db", 30*time.Second, n, regexp.MustCompile(`(?m)^\(4 rows\)$`))
	books := p.demoText()[n:out]
	for _, title := range []string{"Foundation", "I, Robot", "Carrie", "Cujo"} {
		if !strings.Contains(books, title) {
			p.t.Errorf("the books of examples.db do not include %q", title)
		}
	}
	n = p.waitDemo("the shell prompt after usql -c", 30*time.Second, out, shellPrompt)

	// A dump of examples.db loads into a new DuckDB file, which DuckDB
	// writes into the files of the shell when usql closes it.
	n = p.typeLine("usql sq:examples.db")
	n = p.waitDemo("usql opens examples.db", 30*time.Second, n, examplesPrompt)
	n = p.typeLine(`\dump -target duckdb examples.sql`)
	n = p.waitDemo(`\dump -target duckdb`, 30*time.Second, n, examplesPrompt)
	n = p.typeLine(`\c dk:books.duckdb`)
	n = p.waitDemo(`\c dk:books.duckdb`, 60*time.Second, n, duckdbPrompt)
	n = p.typeLine(`\i examples.sql`)
	n = p.waitDemo(`\i examples.sql`, 30*time.Second, n, regexp.MustCompile(`(?m)^INSERT 4$`))
	n = p.waitDemo(`the prompt after \i`, 30*time.Second, n, duckdbPrompt)
	n = p.typeLine("select title from books order by book_id;")
	out = p.waitDemo("the books in DuckDB", 30*time.Second, n, regexp.MustCompile(`(?m)^\(4 rows\)$`))
	if books := p.demoText()[n:out]; !strings.Contains(books, "Foundation") || strings.Contains(books, "error") {
		p.t.Errorf("the books in DuckDB are not those of examples.db:\n%s", books)
	}
	n = p.typeLine(`\q`)
	n = p.waitDemo(`\q of DuckDB`, 30*time.Second, n, shellPrompt)
	n = p.typeLine("usql books.duckdb -c 'select count(*) from books'")
	n = p.waitDemo("usql -c on books.duckdb", 60*time.Second, n, regexp.MustCompile(`(?m)^\s+4\n\(1 row\)$`))
	n = p.waitDemo("the shell prompt after books.duckdb", 30*time.Second, n, shellPrompt)

	// DuckDB reads a SQLite file with its SQLite extension, which duckdbwasm
	// links. It cannot write to the file (duckdbwasm's D14).
	n = p.typeLine("usql dk:northwind.db -c 'select count(*) from orders'")
	n = p.waitDemo("usql dk: on northwind.db", 60*time.Second, n, regexp.MustCompile(`(?m)^\s+830\n\(1 row\)$`))
	n = p.waitDemo("the shell prompt after dk:northwind.db", 30*time.Second, n, shellPrompt)
	n = p.typeLine("usql dk:northwind.db -c 'delete from orders'")
	n = p.waitDemo("a write to northwind.db with dk:", 30*time.Second, n, regexp.MustCompile(`(?m)^error: `))
	n = p.waitDemo("the shell prompt after the write", 30*time.Second, n, shellPrompt)
	n = p.typeLine("usql northwind.db -c 'select count(*) from orders'")
	n = p.waitDemo("northwind.db after the write", 30*time.Second, n, regexp.MustCompile(`(?m)^\s+830\n\(1 row\)$`))
	p.waitDemo("the shell prompt after sq: on northwind.db", 30*time.Second, n, shellPrompt)
	// the page prefetched each module, and the shell and the drivers got it
	// from the cache of the browser, so the server sent each one once
	for _, file := range demoModules {
		if got := wasmSent.get("/demo/" + file); got != 1 {
			p.t.Errorf("the server sent %s %d times, want once, by the prefetch of the page", file, got)
		}
	}
	p.checkClean()
}

// checkPager runs a query whose result is taller than the terminal. It opens in
// less, on the alternate screen, and q goes back to the prompt.
func (p *tab) checkPager() {
	p.t.Helper()
	p.typeLine("select order_id from orders;")
	p.waitDemo("less", 30*time.Second, 0, regexp.MustCompile(`(?m)^\s+order_id\s*\n[^$]*\n:$`))
	if err := chromedp.Do(p.ctx, chromedp.KeyEvent("q")); err != nil {
		p.t.Fatalf("typing q: %v", err)
	}
	p.waitDemo("the prompt after less", 30*time.Second, 0, regexp.MustCompile(`from orders;\nsq:/home/user/northwind\.db=>$`))
}

// chartsJS returns the number of the images of the terminal, and the number of
// those that the terminal shows.
const chartsJS = `(() => {
	const all = [...document.querySelectorAll(".usql-terminal__images img")];
	return [all.length, all.filter((i) => !i.hidden && i.naturalWidth > 0).length];
})()`

// checkCharts runs charts.sql, whose seven charts the page draws over the
// terminal. An image goes away when a command clears the screen.
func (p *tab) checkCharts() {
	p.t.Helper()
	wait := func(what string, ok func(all, shown int) bool) {
		p.t.Helper()
		var n []int
		for end := time.Now().Add(60 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
			var err error
			if n, err = chromedp.Run(p.ctx, chromedp.Evaluate[[]int](chartsJS)); err != nil {
				p.t.Fatalf("reading the images: %v", err)
			}
			if ok(n[0], n[1]) {
				return
			}
		}
		p.t.Fatalf("%s: the terminal has %v images, all and shown. It shows:\n%s", what, n, tail(p.demoText(), 40))
	}
	n := p.typeLine(`\i charts.sql`)
	wait(`\i charts.sql`, func(all, shown int) bool { return all == 7 && shown > 0 })
	p.waitDemo("the prompt after the charts", 30*time.Second, n, northwindPrompt)
	if text := p.demoText(); strings.Contains(text, "error:") {
		p.t.Errorf("charts.sql printed an error:\n%s", tail(text, 60))
	}
	p.typeLine(`\! clear`)
	wait("clear", func(_, shown int) bool { return shown == 0 })
	p.waitDemo("the prompt after clear", 30*time.Second, 0, northwindPrompt)
}

// testFullWindow opens the packer's page of the demo at /demo/, which shows
// the shell in the whole window. It checks that the shell gets the time zone
// of the browser, and runs one query.
func testFullWindow(p *tab) {
	p.setDemoZone()
	p.load("dark", "/demo/")
	p.waitDemo("the shell starts", 90*time.Second, 0, shellPrompt)
	if err := chromedp.Do(p.ctx, chromedp.Click(chromedp.JSPath(`document.querySelector("#terminal")`))); err != nil {
		p.t.Fatalf("clicking the terminal: %v", err)
	}
	p.checkDemoZone()
	n := p.typeLine("usql northwind.db -c 'select count(*) from orders'")
	n = p.waitDemo("usql -c on northwind.db", 30*time.Second, n, regexp.MustCompile(`(?m)^\s+830\n\(1 row\)$`))
	p.waitDemo("the shell prompt after usql -c", 30*time.Second, n, shellPrompt)
	p.checkClean()
}

// setDemoZone gives the browser the time zone demoZone.
func (p *tab) setDemoZone() {
	p.t.Helper()
	err := chromedp.Do(p.ctx, chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
		_, err := cdp.Call(ctx, tg, emulation.SetTimezoneOverride, emulation.SetTimezoneOverrideParams{TimezoneID: demoZone})
		return err
	}))
	if err != nil {
		p.t.Fatalf("setting the time zone: %v", err)
	}
}

// checkDemoZone checks that the shell of the demo has the time zone of the
// browser. It returns the offset of the end of the prompt that follows.
func (p *tab) checkDemoZone() int {
	p.t.Helper()
	// The page gives the shell the time zone of the browser in TZ, and the
	// shell finds its rules in the zones that hail builds in.
	n := p.typeLine(`echo "<$TZ> $(printf '%(%Z)T' -1)"`)
	n = p.waitDemo("the time zone of the browser", 30*time.Second, n, regexp.MustCompile(`(?m)^<`+demoZone+`> JST$`))
	return p.waitDemo("the shell prompt after the time zone", 30*time.Second, n, shellPrompt)
}

// terminalState returns the state of the terminal of the page.
func (p *tab) terminalState() string {
	p.t.Helper()
	s, err := chromedp.Run(p.ctx, chromedp.Evaluate[string](`window.usqlTerminal?.state ?? ""`))
	if err != nil {
		p.t.Fatalf("reading the state of the terminal: %v", err)
	}
	return s
}

// typeLine types s and Enter into the terminal of the demo. It returns the
// length of the text of the buffer before it typed, so that a wait looks
// only at the output that follows.
func (p *tab) typeLine(s string) int {
	p.t.Helper()
	n := len(p.demoText())
	if err := chromedp.Do(p.ctx, chromedp.KeyEvent(s), chromedp.KeyEvent(kb.Enter)); err != nil {
		p.t.Fatalf("typing %q: %v", s, err)
	}
	return n
}

// waitDemo waits until the text of the buffer of the terminal of the demo,
// from the offset from on, matches re. It returns the offset of the end of
// the match.
func (p *tab) waitDemo(what string, d time.Duration, from int, re *regexp.Regexp) int {
	p.t.Helper()
	var text string
	for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		text = p.demoText()
		if from > len(text) {
			from = len(text)
		}
		if m := re.FindStringIndex(text[from:]); m != nil {
			return from + m[1]
		}
	}
	p.t.Fatalf("%s: the terminal did not show %s in %v. It shows:\n%s", what, re, d, tail(text, 40))
	return 0
}

// demoText returns the text of the buffer of the terminal of the demo.
func (p *tab) demoText() string {
	p.t.Helper()
	s, err := chromedp.Run(p.ctx, chromedp.Evaluate[string](demoJS))
	if err != nil {
		p.t.Fatalf("reading the terminal: %v", err)
	}
	return s
}

// tail returns the last n lines of s.
func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
