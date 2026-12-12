// Command northwind demonstrates using generated models for the northwind
// sample database.
//
// The database is the northwind fixture of dbmeta, which dbrun builds. See
// README.md for how to make it and run the example.
//
// Each database has a file that registers the code generated for it. The
// file for SAP HANA builds only with the tag hdb, as its driver does.
//
//go:debug x509negativeserial=1
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/user"
	"slices"

	"github.com/xo/dburl"
	"github.com/xo/dburl/passfile"
)

func main() {
	verbose := flag.Bool("v", false, "verbose")
	typ := flag.String("type", "", "the database, such as postgres or mariadb")
	dsn := flag.String("dsn", "", "dsn")
	flag.Parse()
	if err := run(context.Background(), *verbose, *typ, *dsn); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// runner is the code generated for one database.
type runner struct {
	setLogger func(any)
	run       func(context.Context, *sql.DB) error
}

// runners are the runners of the databases, by the name that gen.sh gives
// each database.
var runners = make(map[string]runner)

// register registers the runner of a database.
func register(typ string, setLogger func(any), f func(context.Context, *sql.DB) error) {
	runners[typ] = runner{setLogger: setLogger, run: f}
}

func run(ctx context.Context, verbose bool, typ, dsn string) error {
	// the type names the code, because MariaDB has the URL of MySQL
	r, ok := runners[typ]
	if !ok {
		return fmt.Errorf("-type %q is not one of %q", typ, slices.Sorted(maps.Keys(runners)))
	}
	if verbose {
		r.setLogger(func(s string, v ...any) {
			fmt.Printf("-------------------------------------\nQUERY: %s\n  VAL: %v\n\n", s, v)
		})
	}
	v, err := user.Current()
	if err != nil {
		return err
	}
	u, err := parse(dsn)
	if err != nil {
		return err
	}
	db, err := passfile.OpenURL(u, v.HomeDir, "dbtplpass")
	if err != nil {
		return err
	}
	defer db.Close()
	return r.run(ctx, db)
}

func parse(dsn string) (*dburl.URL, error) {
	v, err := dburl.Parse(dsn)
	if err != nil {
		return nil, err
	}
	switch v.Dialect {
	case "mysql":
		q := v.Query()
		q.Set("parseTime", "true")
		v.RawQuery = q.Encode()
		return dburl.Parse(v.String())
	}
	return v, nil
}
