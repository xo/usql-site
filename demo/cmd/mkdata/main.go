// Command mkdata makes the databases of the demo from their scripts. It runs
// each script of data/ in a database in memory, with the sqlite3wasm driver
// that the demo runs, and writes the database file beside the scripts:
//
//	go run ./cmd/mkdata [-dir data]
//
// northwind.db holds northwind.sql and then northwind-hr.sql. examples.db
// holds examples.sql. The demo embeds the files, and the page loads them
// with sqlite3wasm.Preload.
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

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

func main() {
	dir := flag.String("dir", "data", "the folder of the scripts and the databases")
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
