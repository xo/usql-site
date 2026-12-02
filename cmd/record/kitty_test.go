package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

// fakeScreen is a screen that moves the cursor down by rows lines for each
// Kitty image that it is given, and scrolls when the cursor passes the last
// row.
type fakeScreen struct {
	rows, imageRows int
	x, y, scrolled  int
	written         bytes.Buffer
}

func (s *fakeScreen) Write(p []byte) {
	s.written.Write(p)
	if bytes.HasPrefix(p, []byte(apcStart)) {
		keys, _ := parseKitty(p)
		if keys["m"] != "1" && keys["a"] != "q" {
			s.down(s.imageRows - 1)
			s.x = 10
		}
		return
	}
	for _, c := range p {
		switch c {
		case '\n':
			s.down(1)
		case '\r':
			s.x = 0
		default:
			s.x++
		}
	}
}

func (s *fakeScreen) down(n int) {
	for range n {
		if s.y == s.rows-1 {
			s.scrolled++
		} else {
			s.y++
		}
	}
}

func (s *fakeScreen) Cursor() (int, int) { return s.x, s.y }
func (s *fakeScreen) Scrolled() int      { return s.scrolled }

// pngOf returns a PNG of w by h pixels.
func pngOf(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	img.SetNRGBA(0, 0, color.NRGBA{255, 0, 0, 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestRewriter checks that a Kitty image, sent in chunks and split across
// reads, becomes one image sequence with the moves of the cursor, and that a
// query leaves nothing in the recording.
func TestRewriter(t *testing.T) {
	data := base64.StdEncoding.EncodeToString(pngOf(t, 18, 38))
	out := "before\r\n" +
		apcStart + "i=31,s=1,v=1,a=q,t=d,f=24;AAAA" + apcEnd +
		apcStart + "a=T,f=100,m=1;" + apcEnd +
		apcStart + "m=1;" + data[:10] + apcEnd +
		apcStart + "m=0;" + data[10:] + apcEnd +
		"\r\nafter"
	scr := &fakeScreen{rows: 5, imageRows: 6}
	r := &rewriter{screen: scr}
	var got strings.Builder
	// split the output into reads of 7 bytes, so that sequences are cut
	for b := []byte(out); len(b) != 0; {
		n := min(7, len(b))
		s, err := r.write(b[:n])
		if err != nil {
			t.Fatal(err)
		}
		got.WriteString(s)
		b = b[n:]
	}
	if scr.written.String() != out {
		t.Errorf("the screen was given %q, want the output as it is", scr.written.String())
	}
	s := got.String()
	if strings.Contains(s, apcStart) {
		t.Errorf("the recording holds a Kitty sequence: %q", s)
	}
	if n := strings.Count(s, imageOSC); n != 1 {
		t.Fatalf("the recording holds %d images, want 1: %q", n, s)
	}
	head, rest, _ := strings.Cut(s, imageOSC)
	if head != "before\r\n" {
		t.Errorf("before the image the recording holds %q", head)
	}
	fields, moves, _ := strings.Cut(rest, "\a")
	parts := strings.Split(fields, ";")
	if len(parts) != 3 || parts[0] != "18" || parts[1] != "38" {
		t.Errorf("the image sequence holds %q, want 18;38;PNG", parts[:min(2, len(parts))])
	}
	// the cursor was on row 1 and went down 5 lines on a screen of 5 rows:
	// 3 moves and 2 scrolls, then to column 10
	if want := "\n\n\n\n\n\x1b[11G\r\nafter"; moves != want {
		t.Errorf("after the image the recording holds %q, want %q", moves, want)
	}
}

// TestDecodeKitty checks the raw formats of the Kitty graphics protocol.
func TestDecodeKitty(t *testing.T) {
	rgb := base64.StdEncoding.EncodeToString([]byte{1, 2, 3, 4, 5, 6})
	img, err := decodeKitty(map[string]string{"f": "24", "s": "2", "v": "1"}, rgb)
	if err != nil {
		t.Fatal(err)
	}
	if c := color.NRGBAModel.Convert(img.At(1, 0)).(color.NRGBA); c != (color.NRGBA{4, 5, 6, 255}) {
		t.Errorf("the second pixel is %v", c)
	}
	if _, err := decodeKitty(map[string]string{"f": "32", "s": "2", "v": "2"}, rgb); err == nil {
		t.Error("an image with too few bytes decodes")
	}
}
