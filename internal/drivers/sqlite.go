//go:build (!no_drivers || moderncsqlite) && !no_moderncsqlite

package drivers

// The package sqlite gives every SQLite3 URL to modernc.org/sqlite.
import _ "github.com/xo/dbtpl/internal/sqlite"
