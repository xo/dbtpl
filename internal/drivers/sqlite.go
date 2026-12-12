//go:build (!no_drivers || moderncsqlite) && !no_moderncsqlite

package drivers

import (
	"github.com/xo/dburl"
)

// init points the sqlite3 scheme of dburl at modernc.org/sqlite, the one
// SQLite3 driver that dbtpl links (D016). dburl opens a URL with the scheme
// sq, sqlite or sqlite3, and a file with the header of SQLite, through the
// sqlite3 scheme, which names the driver of github.com/mattn/go-sqlite3.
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
