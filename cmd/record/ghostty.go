//go:build ghostty

package main

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"

	"go.mitchellh.com/libghostty"
)

// ghosttyScreen is a terminal of libghostty-vt, the terminal of Ghostty as a
// library. It answers the queries that a program writes, as Ghostty does, so
// that usql finds that the terminal draws Kitty images.
type ghosttyScreen struct {
	term *libghostty.Terminal
}

// newScreen returns a terminal of cols and rows that writes its answers to
// pty.
func newScreen(cols, rows int, pty io.Writer) (screen, func(), error) {
	if err := libghostty.SysSetDecodePng(decodePNG); err != nil {
		return nil, nil, fmt.Errorf("setting the PNG decoder of libghostty: %w", err)
	}
	term, err := libghostty.NewTerminal(
		libghostty.WithSize(uint16(cols), uint16(rows)),
		libghostty.WithMaxScrollbackLines(100000),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("making the terminal: %w", err)
	}
	if err := term.Resize(uint16(cols), uint16(rows), cellWidth, cellHeight); err != nil {
		term.Close()
		return nil, nil, fmt.Errorf("sizing the terminal: %w", err)
	}
	limit := uint64(256 << 20)
	if err := term.SetKittyImageStorageLimit(&limit); err != nil {
		term.Close()
		return nil, nil, fmt.Errorf("turning on Kitty images: %w", err)
	}
	version := "ghostty"
	if info, err := libghostty.GetBuildInfo(); err == nil && info.VersionString != "" {
		version += " " + info.VersionString
	}
	term.SetEffectWritePty(func(_ *libghostty.Terminal, data []byte) {
		_, _ = pty.Write(data)
	})
	term.SetEffectXtversion(func(*libghostty.Terminal) string { return version })
	term.SetEffectSize(func(*libghostty.Terminal) (libghostty.SizeReportSize, bool) {
		return libghostty.SizeReportSize{
			Rows:       uint16(rows),
			Columns:    uint16(cols),
			CellWidth:  cellWidth,
			CellHeight: cellHeight,
		}, true
	})
	return &ghosttyScreen{term: term}, term.Close, nil
}

// Write satisfies the screen interface.
func (s *ghosttyScreen) Write(p []byte) {
	if len(p) != 0 {
		_, _ = s.term.Write(p)
	}
}

// Cursor satisfies the screen interface.
func (s *ghosttyScreen) Cursor() (int, int) {
	x, _ := s.term.CursorX()
	y, _ := s.term.CursorY()
	return int(x), int(y)
}

// Scrolled satisfies the screen interface.
func (s *ghosttyScreen) Scrolled() int {
	n, _ := s.term.ScrollbackRows()
	return int(n)
}

// decodePNG decodes a PNG image of the Kitty graphics protocol for
// libghostty, which has no decoder of its own.
func decodePNG(data []byte) (*libghostty.SysImage, error) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decoding PNG: %w", err)
	}
	b := img.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	return &libghostty.SysImage{Width: uint32(b.Dx()), Height: uint32(b.Dy()), Data: rgba.Pix}, nil
}
