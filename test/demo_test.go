package test

import (
	"regexp"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// The prompts of the demo. hail ends its prompt with "$ ", and usql names
// the database in its prompt.
var (
	shellPrompt     = regexp.MustCompile(`(?m)^hail-[^\n]*\$$`)
	northwindPrompt = regexp.MustCompile(`(?m)^sq:northwind\.db=>$`)
)

// demoJS returns the lines of the buffer of the terminal of the demo, with
// no spaces at the end of a line. It leaves out the blank lines at the end,
// which are the rows of the screen that nothing wrote yet. So the text
// before a command is the start of the text after it.
const demoJS = `(() => {
	if (!window.hail) return "";
	const b = hail.term.buffer.active, out = [];
	for (let i = 0; i < b.length; i++) out.push(b.getLine(i).translateToString(true));
	return out.join("\n").replace(/\n+$/, "");
})()`

// testDemo opens the demo at /demo/, and types into its terminal as a
// person does. It runs usql on both databases of the demo, and reads each
// result from the buffer of the terminal.
func testDemo(p *tab) {
	p.load("dark", "/demo/")
	// The browser compiles the module of the demo before the shell starts.
	p.waitDemo("the shell starts", 90*time.Second, 0, shellPrompt)
	if err := chromedp.Do(p.ctx, chromedp.Click(chromedp.JSPath(`document.querySelector("#terminal")`))); err != nil {
		p.t.Fatalf("clicking the terminal: %v", err)
	}

	n := p.typeLine("usql sq:northwind.db")
	n = p.waitDemo("usql opens northwind.db", 30*time.Second, n, northwindPrompt)

	n = p.typeLine("select count(*) from orders;")
	p.waitDemo("the query of the orders", 30*time.Second, n, regexp.MustCompile(`(?m)^\s+830\n\(1 row\)$`))

	// \dt lists the tables of northwind.sql and northwind-hr.sql.
	n = p.typeLine(`\dt`)
	p.waitDemo(`\dt`, 30*time.Second, n, regexp.MustCompile(`(?m)^\(17 rows\)$`))

	n = p.typeLine(`\q`)
	n = p.waitDemo(`\q`, 30*time.Second, n, shellPrompt)

	n = p.typeLine("usql sq:examples.db -c 'select title from books order by book_id'")
	out := p.waitDemo("usql -c on examples.db", 30*time.Second, n, regexp.MustCompile(`(?m)^\(4 rows\)$`))
	books := p.demoText()[n:out]
	for _, title := range []string{"Foundation", "I, Robot", "Carrie", "Cujo"} {
		if !strings.Contains(books, title) {
			p.t.Errorf("the books of examples.db do not include %q", title)
		}
	}
	p.waitDemo("the shell prompt after usql -c", 30*time.Second, out, shellPrompt)
	p.checkClean()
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
