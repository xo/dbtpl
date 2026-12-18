// Command a_bit_of_everything demonstrates using generated models for the a_bit_of_everything
// sample database.
//
//go:debug x509negativeserial=1
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"os/user"

	// drivers
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/microsoft/go-mssqldb"
	_ "github.com/xo/dbtpl/internal/sqlite" // SQLite3, for every SQLite3 URL
	_ "github.com/xo/oracle"

	// models
	"github.com/xo/dbtpl/_examples/a_bit_of_everything/mysql"
	"github.com/xo/dbtpl/_examples/a_bit_of_everything/oracle"
	"github.com/xo/dbtpl/_examples/a_bit_of_everything/postgres"
	"github.com/xo/dbtpl/_examples/a_bit_of_everything/sqlite3"
	"github.com/xo/dbtpl/_examples/a_bit_of_everything/sqlserver"

	"github.com/xo/dburl"
	"github.com/xo/dburl/passfile"
)

func main() {
	verbose := flag.Bool("v", false, "verbose")
	dsn := flag.String("dsn", "", "dsn")
	flag.Parse()
	if err := run(context.Background(), *verbose, *dsn); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, verbose bool, dsn string) error {
	if verbose {
		logger := func(s string, v ...any) {
			fmt.Printf("-------------------------------------\nQUERY: %s\n  VAL: %v\n\n", s, v)
		}
		mysql.SetLogger(logger)
		oracle.SetLogger(logger)
		postgres.SetLogger(logger)
		sqlite3.SetLogger(logger)
		sqlserver.SetLogger(logger)
	}
	v, err := user.Current()
	if err != nil {
		return err
	}
	// parse url
	u, err := parse(dsn)
	if err != nil {
		return err
	}
	// open database
	db, err := passfile.OpenURL(u, v.HomeDir, "dbtplpass")
	if err != nil {
		return err
	}
	var f func(context.Context, *sql.DB) error
	switch u.Dialect {
	case "mysql":
		f = runMysql
	case "oracle":
		f = runOracle
	case "postgres":
		f = runPostgres
	case "sqlite3":
		f = runSqlite3
	case "sqlserver":
		f = runSqlserver
	}
	return f(ctx, db)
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
