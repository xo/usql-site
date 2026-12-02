//go:build !ghostty

package main

import (
	"errors"
	"io"
)

// newScreen fails, because the recorder needs the terminal of libghostty-vt,
// which a build has only with the build tag ghostty. scripts/record.sh builds
// libghostty-vt and runs the recorder with the tag.
func newScreen(int, int, io.Writer) (screen, func(), error) {
	return nil, nil, errors.New("the recorder needs libghostty-vt: run it with bash scripts/record.sh")
}
