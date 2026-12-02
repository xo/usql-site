package main

import (
	"context"
	"slices"
	"testing"
)

func TestLines(t *testing.T) {
	h, err := newHighlighter()
	if err != nil {
		t.Fatal(err)
	}
	got, err := h.lines(context.Background(), "sql", []byte("\\set n 7\nselect '<b>' from t where id = :n; /* a\nb */"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		`<span style="color:#61afef">\set</span> n 7`,
		`<span style="color:#c678dd">select</span> <span style="color:#98c379">&#39;&lt;b&gt;&#39;</span> <span style="color:#61afef">from</span> t <span style="color:#61afef">where</span> id <span style="color:#c678dd">=</span> :n; <span style="color:#5c6370;font-style:italic">/* a</span>`,
		`<span style="color:#5c6370;font-style:italic">b */</span>`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

func TestLinesOfShellAndJSON(t *testing.T) {
	h, err := newHighlighter()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		language string
		src      string
		want     string
	}{
		{"sh", "usql --version # x", `<span style="color:#61afef">usql</span> <span style="color:#61afef">--version</span> <span style="color:#5c6370;font-style:italic"># x</span>`},
		// The shell command of \! is bash, which the injection query of usql
		// gives to the grammar of bash.
		{"sql", `\! ls | wc`, `<span style="color:#61afef">\!</span> <span style="color:#61afef">ls</span> <span style="color:#e06c75">|</span> <span style="color:#61afef">wc</span>`},
		{"json", `{"a": [1, null]}`, `{<span style="color:#98c379">&#34;a&#34;</span>: [<span style="color:#d19a66">1</span>, <span style="color:#d19a66">null</span>]}`},
	} {
		got, err := h.lines(context.Background(), test.language, []byte(test.src))
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{test.want}; !slices.Equal(got, want) {
			t.Errorf("%s %q: got\n%q\nwant\n%q", test.language, test.src, got, want)
		}
	}
}

func TestLinesOfAnotherLanguage(t *testing.T) {
	h, err := newHighlighter()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.lines(context.Background(), "yaml", []byte("a: 1")); err == nil {
		t.Error("lines colored yaml, which has no grammar")
	}
}

func TestKey(t *testing.T) {
	// src/lib/highlight.test.mjs checks the same key.
	if got, want := Key("sql", "select 1;"), "sql:354b7196c9ba5fb4b21cf615bb6ec4cd5c07503c34229feef033fc081a8c03f4"; got != want {
		t.Errorf("Key = %s, want %s", got, want)
	}
}
