//go:build (!no_drivers || moderncsqlite) && !no_moderncsqlite

package drivers

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xo/dburl"
)

// TestSqliteOpensModernc checks that every SQLite3 URL, and a SQLite3 file,
// opens the driver of modernc.org/sqlite, which registers itself as sqlite.
func TestSqliteOpensModernc(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "a.db")
	// the header of SQLite, which dburl reads to name the scheme of a file
	if err := os.WriteFile(file, []byte("SQLite format 3\x00"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"sq:" + file, "sqlite:" + file, "sqlite3:" + file, "moderncsqlite:" + file, file} {
		u, err := dburl.Parse(s)
		if err != nil {
			t.Errorf("%s: %v", s, err)
			continue
		}
		if u.Driver != "sqlite" {
			t.Errorf("%s opens the driver %q, want sqlite", s, u.Driver)
		}
		if u.Dialect != "sqlite3" {
			t.Errorf("%s has the dialect %q, want sqlite3", s, u.Dialect)
		}
	}
}
