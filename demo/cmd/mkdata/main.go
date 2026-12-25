// Command mkdata makes the databases of the demo from their scripts. It runs
// each script of data/ in a database in memory, with the sqlite3wasm driver
// that the demo runs, and writes the database file beside the scripts:
//
//	go run ./cmd/mkdata [-dir data]
//
// northwind.db holds northwind.sql and then northwind-hr.sql. examples.db
// holds examples.sql. The demo embeds the files, and the page loads them
// with sqlite3wasm.Preload.
//
// It also copies the scripts of the gallery of the site that a page can run,
// and their Vega-Lite files, to charts/ in the same folder. A copy draws its
// charts in the terminal, and not to a file.
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"

	"github.com/xo/sqlite3wasm"
)

// databases holds each database of the demo, with its scripts in the order
// that they run.
var databases = []struct {
	name    string
	scripts []string
}{
	{"northwind.db", []string{"northwind.sql", "northwind-hr.sql"}},
	{"examples.db", []string{"examples.sql"}},
}

// gallery holds the scripts of the gallery whose data a page of another site
// can read. The servers of the others do not allow it (W22).
var gallery = []string{"co2", "power", "quakes", "ridges", "stock", "weather"}

// fileOption matches the option of \chart that writes a file.
var fileOption = regexp.MustCompile(` file=\S+`)

func main() {
	dir := flag.String("dir", "data", "the folder of the scripts and the databases")
	src := flag.String("gallery", "../gallery", "the folder of the gallery")
	flag.Parse()
	ctx := context.Background()
	for _, d := range databases {
		data, err := build(ctx, *dir, d.scripts)
		if err != nil {
			log.Fatalf("%s: %v", d.name, err)
		}
		if err := os.WriteFile(filepath.Join(*dir, d.name), data, 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s: %d bytes\n", d.name, len(data))
	}
	if err := copyGallery(*src, filepath.Join(*dir, "charts")); err != nil {
		log.Fatal(err)
	}
}

// copyGallery writes the scripts of gallery and their Vega-Lite files from the
// folder src to the folder dir, which it makes again.
func copyGallery(src, dir string) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, name := range gallery {
		script, err := os.ReadFile(filepath.Join(src, name+".sql"))
		if err != nil {
			return err
		}
		script = fileOption.ReplaceAll(script, nil)
		if err := os.WriteFile(filepath.Join(dir, name+".sql"), script, 0o644); err != nil {
			return err
		}
		// co2 has more than one file, co2-1.json to co2-5.json
		specs, err := filepath.Glob(filepath.Join(src, "charts", name+"*.json"))
		if err != nil {
			return err
		}
		for _, spec := range specs {
			data, err := os.ReadFile(spec)
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(dir, filepath.Base(spec)), data, 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// build runs the scripts in dir in a new database in memory, and returns the
// content of the database file.
func build(ctx context.Context, dir string, scripts []string) ([]byte, error) {
	db, err := sql.Open(sqlite3wasm.Name, ":memory:")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	for _, name := range scripts {
		buf, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		if _, err := conn.ExecContext(ctx, string(buf)); err != nil {
			return nil, fmt.Errorf("running %s: %w", name, err)
		}
	}
	// VACUUM writes the file without the free pages that the scripts left
	if _, err := conn.ExecContext(ctx, "VACUUM"); err != nil {
		return nil, err
	}
	var data []byte
	err = conn.Raw(func(c any) error {
		sc, ok := c.(*sqlite3wasm.Conn)
		if !ok {
			return fmt.Errorf("the connection is a %T, not a *sqlite3wasm.Conn", c)
		}
		data, err = sc.Serialize(ctx, "main")
		return err
	})
	return data, err
}
