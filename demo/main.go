// Command demo is the demo of usql.app: the hail shell, in a browser, with
// usql as one of its commands (usql's D9). usql has the drivers sqlite3wasm
// and duckdbwasm and no other, and two SQLite databases that the program
// holds: Northwind and the examples of the site. Each driver opens a file of
// the shell, and fetches its module beside the page when usql first opens a
// database of it.
//
// The page that runs it comes from hail's packer, which builds this package
// for GOOS=js with Go. In another build, the program runs hail with the
// command usql, for a test.
//
//	go run ./cmd/mkdata
//	go tool web -go -vendor -pkg . -o ../public/demo
package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/xo/duckdbwasm"
	"github.com/xo/hail/app"
	"github.com/xo/hail/vfs"
	"github.com/xo/sqlite3wasm"
)

// data holds the databases and the charts of the gallery, which go run
// ./cmd/mkdata makes, and the files that the shell starts with.
//
//go:embed data/*.db data/charts home
var data embed.FS

// home is the home directory of the shell, /home/user, as a name in the
// files of the shell. A vfs.Mem takes the names of io/fs, with no leading
// slash.
const home = "home/user"

// uid and gid are the IDs of the user of the shell, user, which hail gives
// a page (its W136). The files of home belong to that user, so that the
// shell and usql can write there.
const uid, gid = 1000, 1000

func main() {
	files, err := load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "demo:", err)
		os.Exit(1)
	}
	// both drivers start a database from the file of the shell that usql
	// names, and write it back when usql closes it, as the user of the
	// shell. usql names the file by its absolute path, such as
	// /home/user/northwind.db, which dburl makes from the directory of usql
	user := files.As(uid, gid, nil)
	sqlite3wasm.SetLoader(loader(user))
	sqlite3wasm.SetSaver(saver(user))
	duckdbwasm.SetLoader(loader(user))
	duckdbwasm.SetSaver(saver(user))
	app.Main(app.WithApplets(usqlCommand), app.WithFiles(files))
}

// loader returns the loader of a driver, which reads the file name of files.
// A file that does not exist starts an empty database, which the saver then
// writes.
func loader(files *vfs.Mem) func(ctx context.Context, name string) ([]byte, error) {
	return func(_ context.Context, name string) ([]byte, error) {
		buf, err := fs.ReadFile(files, strings.TrimPrefix(name, "/"))
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return buf, err
	}
}

// saver returns the saver of a driver, which writes data into the file name
// of files.
func saver(files *vfs.Mem) func(ctx context.Context, name string, data []byte) error {
	return func(_ context.Context, name string, data []byte) error {
		return writeFile(files, strings.TrimPrefix(name, "/"), data)
	}
}

// load returns the files of the shell: the files of home, and a copy of each
// database in the home directory, which usql opens as in
// usql sq:northwind.db. root owns /home, and the user of the shell owns what
// is in it.
func load() (*vfs.Mem, error) {
	files := vfs.NewMem()
	root, user := files.As(0, 0, nil), files.As(uid, gid, nil)
	if err := root.Mkdir("home", 0o755); err != nil {
		return nil, err
	}
	if err := root.Mkdir(home, 0o755); err != nil {
		return nil, err
	}
	if err := vfs.Chown(root, home, uid, gid); err != nil {
		return nil, err
	}
	dbs, err := fs.Glob(data, "data/*.db")
	if err != nil {
		return nil, err
	}
	for _, name := range dbs {
		buf, err := data.ReadFile(name)
		if err != nil {
			return nil, err
		}
		if err := writeFile(user, path.Join(home, path.Base(name)), buf); err != nil {
			return nil, err
		}
	}
	// the scripts of the gallery go to charts/, and their Vega-Lite files to
	// the directory that usql reads the files of \chart spec= from
	specs := path.Join(home, ".config/usql/charts")
	for _, dir := range []string{"charts", ".config", ".config/usql", ".config/usql/charts"} {
		if err := user.Mkdir(path.Join(home, dir), 0o755); err != nil {
			return nil, err
		}
	}
	charts, err := fs.ReadDir(data, "data/charts")
	if err != nil {
		return nil, err
	}
	for _, d := range charts {
		buf, err := data.ReadFile(path.Join("data/charts", d.Name()))
		if err != nil {
			return nil, err
		}
		dir := path.Join(home, "charts")
		if path.Ext(d.Name()) == ".json" {
			dir = specs
		}
		if err := writeFile(user, path.Join(dir, d.Name()), buf); err != nil {
			return nil, err
		}
	}
	err = fs.WalkDir(data, "home", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		buf, err := data.ReadFile(name)
		if err != nil {
			return err
		}
		return writeFile(user, path.Join(home, name[len("home/"):]), buf)
	})
	return files, err
}

// writeFile writes the file name of files with the content buf.
func writeFile(files *vfs.Mem, name string, buf []byte) error {
	f, err := files.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(buf); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
