// Package sqlite links modernc.org/sqlite, the one SQLite3 driver of dbtpl
// (D016), and gives it every SQLite3 URL. dburl opens a URL with the scheme
// sq, sqlite, sqlite3 or file, and a file with the header of SQLite, through
// the scheme sqlite3, which names the driver of github.com/mattn/go-sqlite3.
// The init of this package points that scheme at modernc.org/sqlite, as usql
// does when it links only that driver.
//
// The driver list of dbtpl imports this package, and so does each example
// program.
package sqlite

import (
	"github.com/xo/dburl"
	_ "modernc.org/sqlite" // the SQLite3 driver
)

func init() {
	s := dburl.Unregister("sqlite3")
	if s == nil {
		return
	}
	s.Generator = dburl.GenModernCSqlite
	s.GoPackage = "modernc.org/sqlite"
	s.DriverURL = "https://gitlab.com/cznic/sqlite"
	s.RequiresCGO = false
	dburl.Register(*s)
}
