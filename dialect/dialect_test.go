package dialect_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/xo/dbmeta"

	"github.com/xo/dbtpl/dialect"

	// A placeholder comes from the dbmeta model of the dialect.
	_ "github.com/xo/dbmeta/models/mysql"
	_ "github.com/xo/dbmeta/models/oracle"
	_ "github.com/xo/dbmeta/models/postgres"
	_ "github.com/xo/dbmeta/models/sqlserver"
)

// TestEveryProfileIsWhole checks each profile for the fields that the
// templates read without a check: a family, a quote, a function call, and an
// insert and an upsert mode that a template knows.
func TestEveryProfileIsWhole(t *testing.T) {
	t.Parallel()
	inserts := []dialect.Insert{
		dialect.InsertNone, dialect.InsertReturning, dialect.InsertThenReturn, dialect.InsertLastID,
		dialect.InsertScopeIdentity, dialect.InsertReturningInto,
	}
	upserts := []dialect.Upsert{
		dialect.UpsertNone, dialect.UpsertOnConflict, dialect.UpsertOnDuplicateKey, dialect.UpsertMerge,
		dialect.UpsertUpdateOrInsert, dialect.UpsertWithPrimaryKey,
	}
	ds := dialect.Dialects()
	if len(ds) < 30 {
		t.Fatalf("expected at least 30 profiles, found %d", len(ds))
	}
	for _, d := range ds {
		p := dialect.For(d)
		switch {
		case p.Dialect != d:
			t.Errorf("%s: the profile names the dialect %s", d, p.Dialect)
		case p.Family == "":
			t.Errorf("%s: the profile has no family", d)
		case p.QuoteOpen == "" || p.QuoteClose == "":
			t.Errorf("%s: the profile has no quote", d)
		case p.Func == "":
			t.Errorf("%s: the profile has no function call", d)
		case !slices.Contains(inserts, p.Insert):
			t.Errorf("%s: the insert mode %q is not one a template knows", d, p.Insert)
		case !slices.Contains(upserts, p.Upsert):
			t.Errorf("%s: the upsert mode %q is not one a template knows", d, p.Upsert)
		case p.Tier != dialect.Tested && p.Tier != dialect.Provisional:
			t.Errorf("%s: the tier %q is not a tier", d, p.Tier)
		}
	}
}

// TestTheTestedTier checks that the tested tier holds the databases that
// the booktest example ran against. A profile moves to the
// tested tier with a decision, and the decision changes this list.
func TestTheTestedTier(t *testing.T) {
	t.Parallel()
	var tested []dbmeta.Dialect
	for _, d := range dialect.Dialects() {
		if dialect.For(d).Tier == dialect.Tested {
			tested = append(tested, d)
		}
	}
	want := []dbmeta.Dialect{dbmeta.DuckDB, dbmeta.MySQL, dbmeta.Oracle, dbmeta.PostgreSQL, dbmeta.SQLite3, dbmeta.SQLServer}
	slices.Sort(want)
	if !slices.Equal(tested, want) {
		t.Errorf("the tested tier holds %v, want %v", tested, want)
	}
}

// TestAnUnknownDialectIsGeneric checks the profile of a dialect with no row.
func TestAnUnknownDialectIsGeneric(t *testing.T) {
	t.Parallel()
	p := dialect.For("nosuchdb")
	if p.Family != dialect.Generic || p.Insert != dialect.InsertNone || p.Upsert != dialect.UpsertNone ||
		p.Tier != dialect.Provisional || p.View {
		t.Errorf("the profile of an unknown dialect is %+v", p)
	}
	if got := p.Placeholder(2); got != "?" {
		t.Errorf("the placeholder of an unknown dialect is %q, want ?", got)
	}
}

// TestPlaceholder checks the bind parameter of the dialects whose templates
// were written before dbmeta, which must not change (D009).
func TestPlaceholder(t *testing.T) {
	t.Parallel()
	tests := []struct {
		d    dbmeta.Dialect
		want string
	}{
		{dbmeta.PostgreSQL, "$2"},
		{dbmeta.SQLite3, "$2"},
		{dbmeta.MySQL, "?"},
		{dbmeta.SQLServer, "@p2"},
		{dbmeta.Oracle, ":2"},
	}
	for _, test := range tests {
		if got := dialect.For(test.d).Placeholder(2); got != test.want {
			t.Errorf("%s: the second placeholder is %q, want %q", test.d, got, test.want)
		}
	}
}

// TestQuote checks that a name is quoted with the quote of the dialect.
func TestQuote(t *testing.T) {
	t.Parallel()
	tests := []struct {
		d    dbmeta.Dialect
		want string
	}{
		{dbmeta.PostgreSQL, `"a b"`},
		{dbmeta.MySQL, "`a b`"},
		{dbmeta.SQLServer, "[a b]"},
	}
	for _, test := range tests {
		if got := dialect.For(test.d).Quote("a b"); got != test.want {
			t.Errorf("%s: quoting a b gives %s, want %s", test.d, got, test.want)
		}
	}
}

// TestTableFunc checks the form of a call to a function that returns a table.
// It has the same two verbs as a call to a function, and it is empty where
// the database has no such function.
func TestTableFunc(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		d    dbmeta.Dialect
		want string
	}{
		{dbmeta.PostgreSQL, "SELECT * FROM %s(%s)"},
		{dbmeta.HANA, "SELECT * FROM %s(%s)"},
		{dbmeta.SQLServer, "SELECT * FROM %s(%s)"},
		{dbmeta.Oracle, "SELECT * FROM TABLE(%s(%s))"},
		{dbmeta.MySQL, ""},
		{dbmeta.SQLite3, ""},
	} {
		if got := dialect.For(test.d).TableFunc; got != test.want {
			t.Errorf("%s: got %q, want %q", test.d, got, test.want)
		}
	}
	for _, d := range dialect.Dialects() {
		if p := dialect.For(d); p.TableFunc != "" && strings.Count(p.TableFunc, "%s") != 2 {
			t.Errorf("%s: %q does not have two verbs", d, p.TableFunc)
		}
	}
	if got := dialect.For(dbmeta.HANA).Func; got != "SELECT %s(%s) FROM DUMMY" {
		t.Errorf("HANA: the call to a function is %q", got)
	}
	if got := dialect.For(dbmeta.Firebird).Func; got != "SELECT %s(%s) FROM RDB$DATABASE" {
		t.Errorf("Firebird: the call to a function is %q", got)
	}
}

// TestIdentity checks how a script writes a column that the database numbers.
func TestIdentity(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		d   dbmeta.Dialect
		exp string
		seq bool
	}{
		{dbmeta.DuckDB, "INTEGER DEFAULT nextval('t_id_seq')", true},
		{dbmeta.Firebird, "INTEGER GENERATED BY DEFAULT AS IDENTITY", false},
		{dbmeta.HANA, "INTEGER GENERATED BY DEFAULT AS IDENTITY", false},
	} {
		p := dialect.For(test.d)
		if s := fmt.Sprintf(p.Identity, "INTEGER", "t_id_seq"); s != test.exp {
			t.Errorf("%s: expected %q, got %q", test.d, test.exp, s)
		}
		if p.CreateSequence != test.seq {
			t.Errorf("%s: expected CreateSequence %t, got %t", test.d, test.seq, p.CreateSequence)
		}
	}
}
