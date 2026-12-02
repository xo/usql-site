package main

import (
	"bytes"
	"cmp"
	"compress/zlib"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"strconv"
	"strings"
)

// The size of a cell, in pixels, of the terminal that records. usql sizes an
// image in pixels, and a terminal puts it on as many cells as it covers. The
// player reads the size from the header of the recording, and draws an image
// at the same size in cells.
const (
	cellWidth  = 9
	cellHeight = 19
)

// imageOSC starts the escape sequence that stands for an image in a
// recording: imageOSC, the width and the height of the image in pixels, and
// the image as base64 PNG, separated by semicolons, and BEL. No terminal
// knows it. The player of the site draws the image at the cursor, and does
// not write the sequence to its terminal. See docs/RECORDING.md.
const imageOSC = "\x1b]5379;image;"

// screen is the terminal that the output of a recording goes to, before it
// goes to the recording. It answers the queries of the programs, and knows
// where the cursor is.
type screen interface {
	// Write writes the output of the shell to the terminal.
	Write(p []byte)
	// Cursor returns the column and the row of the cursor on the screen,
	// from 0.
	Cursor() (int, int)
	// Scrolled returns the number of lines that scrolled off the top of the
	// screen.
	Scrolled() int
}

// rewriter writes the output of the shell to a screen, and returns it for the
// recording. In the recording, a Kitty image that the output shows becomes an
// image sequence of imageOSC, followed by the line feeds and the move of the
// cursor that the screen made for the image. The other sequences of the Kitty
// graphics protocol, such as the queries, are left out.
type rewriter struct {
	screen screen
	// pending is the start of a sequence that the last output did not end.
	pending []byte
	// keys are the keys of the first sequence of the image that is being
	// sent, and data is its data so far, as base64.
	keys map[string]string
	data strings.Builder
}

// apcStart and apcEnd start and end a sequence of the Kitty graphics
// protocol.
const (
	apcStart = "\x1b_G"
	apcEnd   = "\x1b\\"
)

// write writes p to the screen, and returns the output for the recording.
func (r *rewriter) write(p []byte) (string, error) {
	data := append(r.pending, p...)
	r.pending = nil
	var out strings.Builder
	for len(data) != 0 {
		i := bytes.Index(data, []byte(apcStart))
		if i == -1 {
			// the end can be the start of a sequence that the next output
			// ends
			n := len(data) - partialPrefix(data, apcStart)
			r.screen.Write(data[:n])
			out.Write(data[:n])
			r.pending = append([]byte(nil), data[n:]...)
			break
		}
		r.screen.Write(data[:i])
		out.Write(data[:i])
		j := bytes.Index(data[i:], []byte(apcEnd))
		if j == -1 {
			r.pending = append([]byte(nil), data[i:]...)
			break
		}
		seq := data[i : i+j+len(apcEnd)]
		data = data[i+j+len(apcEnd):]
		s, err := r.sequence(seq)
		if err != nil {
			return "", err
		}
		out.WriteString(s)
	}
	return out.String(), nil
}

// sequence writes one sequence of the Kitty graphics protocol to the screen,
// and returns what the recording shows for it.
func (r *rewriter) sequence(seq []byte) (string, error) {
	keys, payload := parseKitty(seq)
	_, y0 := r.screen.Cursor()
	s0 := r.screen.Scrolled()
	r.screen.Write(seq)
	if r.keys == nil {
		r.keys = keys
		r.data.Reset()
	}
	r.data.WriteString(payload)
	if keys["m"] == "1" {
		// more data follows
		return "", nil
	}
	first := r.keys
	r.keys = nil
	if first["a"] != "T" {
		// a query, or an image that is sent and not shown
		return "", nil
	}
	img, err := decodeKitty(first, r.data.String())
	if err != nil {
		return "", fmt.Errorf("reading a Kitty image: %w", err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", fmt.Errorf("encoding a Kitty image: %w", err)
	}
	x1, y1 := r.screen.Cursor()
	lines := y1 - y0 + r.screen.Scrolled() - s0
	b := img.Bounds()
	return fmt.Sprintf("%s%d;%d;%s\a%s\x1b[%dG",
		imageOSC, b.Dx(), b.Dy(), base64.StdEncoding.EncodeToString(buf.Bytes()),
		strings.Repeat("\n", max(lines, 0)), x1+1), nil
}

// partialPrefix returns the length of the longest end of data that is the
// start of prefix.
func partialPrefix(data []byte, prefix string) int {
	for n := min(len(prefix)-1, len(data)); n > 0; n-- {
		if bytes.HasSuffix(data, []byte(prefix[:n])) {
			return n
		}
	}
	return 0
}

// parseKitty returns the keys and the payload of a sequence of the Kitty
// graphics protocol: ESC _ G keys ; payload ESC \.
func parseKitty(seq []byte) (map[string]string, string) {
	body := string(seq[len(apcStart) : len(seq)-len(apcEnd)])
	control, payload, _ := strings.Cut(body, ";")
	keys := make(map[string]string)
	for kv := range strings.SplitSeq(control, ",") {
		if k, v, ok := strings.Cut(kv, "="); ok {
			keys[k] = v
		}
	}
	return keys, payload
}

// decodeKitty decodes the data of a Kitty image, as base64, with the keys of
// its first sequence. The format f is PNG (100), RGB (24) or RGBA (32), the
// width s and the height v give the size of RGB and RGBA, and o=z compresses
// the pixels with zlib.
func decodeKitty(keys map[string]string, data string) (image.Image, error) {
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil, fmt.Errorf("decoding base64: %w", err)
	}
	if keys["o"] == "z" {
		zr, err := zlib.NewReader(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("reading zlib: %w", err)
		}
		if raw, err = io.ReadAll(zr); err != nil {
			return nil, fmt.Errorf("reading zlib: %w", err)
		}
	}
	format := cmp.Or(keys["f"], "32")
	if format == "100" {
		img, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("decoding PNG: %w", err)
		}
		return img, nil
	}
	w, err1 := strconv.Atoi(keys["s"])
	h, err2 := strconv.Atoi(keys["v"])
	if err1 != nil || err2 != nil || w <= 0 || h <= 0 {
		return nil, errors.New("the image has no size")
	}
	n := 4
	if format == "24" {
		n = 3
	} else if format != "32" {
		return nil, fmt.Errorf("unknown format %s", format)
	}
	if len(raw) != w*h*n {
		return nil, fmt.Errorf("the image has %d bytes, want %d", len(raw), w*h*n)
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range w * h {
		c := color.NRGBA{raw[i*n], raw[i*n+1], raw[i*n+2], 255}
		if n == 4 {
			c.A = raw[i*n+3]
		}
		img.SetNRGBA(i%w, i/w, c)
	}
	return img, nil
}
