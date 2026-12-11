package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"syscall"

	"github.com/xo/hail/applet"
	"github.com/xo/hail/vfs"
	"github.com/xo/usql/env"
)

// shellFiles gives usql the files of the shell, through the invocation of
// the command usql. \cd changes the directory of the invocation, so that a
// relative path and a program that usql runs start there.
type shellFiles struct {
	inv *applet.Invocation
}

// resolve returns the file system that holds the path p and its name there.
func (f shellFiles) resolve(p string) (fs.FS, string, error) {
	return f.inv.Resolve(p)
}

// OpenFile satisfies env.Files.
func (f shellFiles) OpenFile(name string, flag int, perm fs.FileMode) (env.File, error) {
	file, err := f.inv.OpenFile(name, flag, perm)
	if err != nil {
		return nil, err
	}
	return namedFile{file, name}, nil
}

// Stat satisfies env.Files.
func (f shellFiles) Stat(name string) (fs.FileInfo, error) {
	return f.inv.Stat(name)
}

// ReadDir satisfies env.Files.
func (f shellFiles) ReadDir(name string) ([]fs.DirEntry, error) {
	fsys, n, err := f.resolve(name)
	if err != nil {
		return nil, err
	}
	return fs.ReadDir(fsys, n)
}

// Mkdir satisfies env.Files.
func (f shellFiles) Mkdir(name string, perm fs.FileMode) error {
	fsys, n, err := f.resolve(name)
	if err != nil {
		return err
	}
	return vfs.Mkdir(fsys, n, perm&^f.inv.Umask)
}

// Rename satisfies env.Files. Both names must be in one file system.
func (f shellFiles) Rename(oldname, newname string) error {
	oldfs, o, err := f.resolve(oldname)
	if err != nil {
		return err
	}
	newfs, n, err := f.resolve(newname)
	if err != nil {
		return err
	}
	if oldfs != newfs {
		return &fs.PathError{Op: "rename", Path: newname, Err: syscall.EXDEV}
	}
	return vfs.Rename(oldfs, o, n)
}

// Remove satisfies env.Files.
func (f shellFiles) Remove(name string) error {
	fsys, n, err := f.resolve(name)
	if err != nil {
		return err
	}
	return vfs.Remove(fsys, n)
}

// Getwd satisfies env.Files.
func (f shellFiles) Getwd() (string, error) {
	return f.inv.Dir, nil
}

// Chdir satisfies env.Files.
func (f shellFiles) Chdir(dir string) error {
	fi, err := f.inv.Stat(dir)
	switch {
	case err != nil:
		return err
	case !fi.IsDir():
		return &fs.PathError{Op: "chdir", Path: dir, Err: syscall.ENOTDIR}
	}
	f.inv.Dir = path.Clean(f.inv.Abs(dir))
	return nil
}

// TempDir satisfies env.Files.
func (shellFiles) TempDir() string {
	return "/tmp"
}

// namedFile is a file of the shell with the name that usql opened it by.
type namedFile struct {
	vfs.File
	name string
}

// Name satisfies env.File.
func (f namedFile) Name() string {
	return f.name
}

// shellRunner runs the programs of usql with the runner of the shell, such
// as sh for \! and nano for \e. The shell runs each one in its own process
// in the browser.
type shellRunner struct {
	inv *applet.Invocation
}

// errNoRunner is the error of a program that the shell cannot run.
var errNoRunner = errors.New("the shell runs no program here")

// Run satisfies env.Runner.
func (r shellRunner) Run(ctx context.Context, c env.Command) (int, error) {
	if r.inv.Runner == nil {
		return -1, errNoRunner
	}
	inv := *r.inv
	inv.Args = c.Args
	inv.Stdin, inv.Stdout, inv.Stderr = c.Stdin, c.Stdout, c.Stderr
	inv.Env = applet.Environ(c.Env)
	if c.Dir != "" {
		inv.Dir = c.Dir
	}
	res, err := r.inv.Runner.Run(ctx, &inv, c.Args)
	switch {
	case err != nil:
		return -1, err
	case res.Signal != 0:
		return res.Status, fmt.Errorf("signal: %v", res.Signal)
	case res.Status != 0:
		return res.Status, fmt.Errorf("exit status %d", res.Status)
	}
	return 0, nil
}

// LookPath satisfies env.Runner.
func (r shellRunner) LookPath(file string) (string, error) {
	return r.inv.LookPath(file)
}
