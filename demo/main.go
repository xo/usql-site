// Command demo is the demo of usql.app: the hail shell, in a browser, with
// usql as one of its commands (usql's D9). usql has the sqlite3wasm driver
// and no other, and two databases that the program holds: Northwind and the
// examples of the site.
//
// The page that runs it comes from hail's packer, which builds this package
// for GOOS=js with Go. In another build, the program runs hail with the
// command usql, for a test.
//
//	go run ./cmd/mkdata
//	go tool web -go -vendor -pkg . -o ../public/demo
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"

	"github.com/xo/hail/app"
	"github.com/xo/hail/vfs"
	"github.com/xo/sqlite3wasm"
)

// data holds the databases, which go run ./cmd/mkdata makes, and the files
// that the shell starts with.
//
//go:embed data/*.db home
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
	app.Main(app.WithApplets(usqlCommand), app.WithFiles(files))
}

// load gives each database to sqlite3wasm, which opens it by its name, as in
// usql sq:northwind.db. It returns the files of the shell: the files of home,
// and a copy of each database in the home directory, so that ls lists them.
// root owns /home, and the user of the shell owns what is in it.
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
		if err := sqlite3wasm.Preload(path.Base(name), buf); err != nil {
			return nil, err
		}
		if err := writeFile(user, path.Join(home, path.Base(name)), buf); err != nil {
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
