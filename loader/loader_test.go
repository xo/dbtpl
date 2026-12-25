package loader

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"testing"

	"github.com/xo/dbmeta"

	xo "github.com/xo/dbtpl/types"

	// the models register what dbmeta knows of each dialect
	_ "github.com/xo/dbmeta/models/duckdb"
	_ "github.com/xo/dbmeta/models/firebird"
	_ "github.com/xo/dbmeta/models/hana"
	_ "github.com/xo/dbmeta/models/oracle"
	_ "github.com/xo/dbmeta/models/postgres"
)

// TestSplitEnum checks that the labels of an enum type are split at the
// commas outside the quotes, with a doubled quote and a backslash read as
// MySQL reads them.
func TestSplitEnum(t *testing.T) {
	t.Parallel()
	tests := []struct {
		typ  string
		want []string
	}{
		{"enum('a','b')", []string{"a", "b"}},
		{"ENUM('sad', 'ok', 'happy')", []string{"sad", "ok", "happy"}},
		{"enum('a,b','c')", []string{"a,b", "c"}},
		{"enum('it''s','x')", []string{"it's", "x"}},
		{`enum('a\'b')`, []string{"a'b"}},
		{"enum('(x)')", []string{"(x)"}},
	}
	for _, test := range tests {
		got, err := SplitEnum(test.typ)
		if err != nil {
			t.Errorf("splitting %s: %v", test.typ, err)
			continue
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("splitting %s gives %q, want %q", test.typ, got, test.want)
		}
	}
	if _, err := SplitEnum("enum"); err == nil {
		t.Error("splitting a type with no labels gives no error")
	}
}

// TestEnumKey checks that two enum types with the same labels have the same
// key, whatever their case and spacing, and that the order of the labels
// counts. DuckDB writes the labels of an enum column in place of its name.
func TestEnumKey(t *testing.T) {
	t.Parallel()
	if enumKey("ENUM('a', 'b')") != enumKey("enum('a','b')") {
		t.Error("two writings of one enum have different keys")
	}
	if enumKey("enum('a','b')") == enumKey("enum('b','a')") {
		t.Error("two enums whose labels differ in order have one key")
	}
	if enumKey("varchar") != "" {
		t.Error("a type with no labels has a key")
	}
}

// TestGenericGoType checks the type mapping of a database with no mapping of
// its own, for the names that several products use for one type.
func TestTableType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		typ, want string
	}{
		{"table", "table"},
		{"BASE TABLE", "table"},
		{"partitioned table", "table"},
		{"container", "table"},
		{"view", "view"},
		{"materialized view", ""},
		{"foreign table", ""},
		{"temporary table", ""},
		{"sequence", ""},
	}
	for _, test := range tests {
		if got := tableType(test.typ); got != test.want {
			t.Errorf("%s is a %q, want %q", test.typ, got, test.want)
		}
	}
}

func TestGenericGoType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		typ      string
		nullable bool
		want     string
	}{
		{"", false, "any"},
		{"", true, "any"},
		{"BIGINT", false, "int64"},
		{"Int64", false, "int64"},
		{"Nullable(Int32)", false, "sql.NullInt64"},
		{"LowCardinality(String)", false, "string"},
		{"LowCardinality(Nullable(String))", false, "sql.NullString"},
		{"VARCHAR", true, "sql.NullString"},
		{"DOUBLE", false, "float64"},
		{"BOOLEAN", false, "bool"},
		{"TIMESTAMP WITH TIME ZONE", false, "time.Time"},
		{"JSON", false, "json.RawMessage"},
		{"BLOB", false, "[]byte"},
		{"BLOB SUB_TYPE 1", true, "sql.NullString"},
		{"BLOB SUB_TYPE TEXT", false, "string"},
		{"BLOB SUB_TYPE 0", true, "[]byte"},
		{"BLOB SUB_TYPE BINARY", false, "[]byte"},
		{"enum('a','b')", false, "string"},
		{"mood", false, "Mood"},
		{"mood", true, "NullMood"},
	}
	for _, test := range tests {
		got, _, err := GenericGoType(xo.Type{Type: test.typ, Nullable: test.nullable}, "public", "int", "uint")
		if err != nil {
			t.Errorf("%s: %v", test.typ, err)
			continue
		}
		if got != test.want {
			t.Errorf("%s (nullable %v) maps to %s, want %s", test.typ, test.nullable, got, test.want)
		}
	}
}

// TestOracleType checks how an Oracle type is written for the Oracle mapping.
func TestOracleType(t *testing.T) {
	t.Parallel()
	tests := []struct{ typ, want string }{
		{"NUMBER", "number(0,0)"},
		{"VARCHAR2(20 CHAR)", "varchar2(20)"},
		{"RAW(16 BYTE)", "raw(16)"},
		{"DATE", "date"},
		{"NUMBER(*,0)", "number(0,0)"},
		{"NUMBER(*,2)", "number(0,2)"},
		{"XMLTYPE", "xmltype"},
		{"VECTOR(3, FLOAT32)", "vector(3, float32)"},
		{`"HR"."ADDRESS_T"`, `"hr"."address_t"`},
	}
	for _, test := range tests {
		if got := oracleType(test.typ); got != test.want {
			t.Errorf("%s is written %s, want %s", test.typ, got, test.want)
		}
	}
}

// TestSqlite3GoType checks the SQLite types whose values a round trip of the
// a_bit_of_everything example reads and writes.
func TestSqlite3GoType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		typ      string
		nullable bool
		want     string
	}{
		{"time", false, "string"},
		{"time with timezone", false, "string"},
		{"time without timezone", true, "sql.NullString"},
		{"timestamp with timezone", false, "Time"},
		{"date", true, "*Time"},
		{"any", false, "string"},
	}
	for _, test := range tests {
		got, _, err := Sqlite3GoType(xo.Type{Type: test.typ, Nullable: test.nullable}, "main", "int", "uint")
		if err != nil {
			t.Fatal(err)
		}
		if got != test.want {
			t.Errorf("%s (nullable %v) maps to %s, want %s", test.typ, test.nullable, got, test.want)
		}
	}
}

// TestSqlserverGoType checks the SQL Server types that the northwind fixture
// of dbmeta holds and that the mapping did not know before it.
func TestSqlserverGoType(t *testing.T) {
	t.Parallel()
	tests := []struct{ typ, want string }{
		{"json", "string"},
		{"geography", "[]byte"},
		{"rowversion", "[]byte"},
		{"timestamp", "[]byte"},
		{"uniqueidentifier", "[]byte"},
		{"nvarchar", "string"},
		{"sysname", "string"},
		{"vector", "string"},
		{"sql_variant", "any"},
	}
	for _, test := range tests {
		got, _, err := SqlserverGoType(xo.Type{Type: test.typ}, "dbo", "int", "uint")
		if err != nil {
			t.Errorf("%s: %v", test.typ, err)
			continue
		}
		if got != test.want {
			t.Errorf("%s maps to %s, want %s", test.typ, got, test.want)
		}
	}
}

// TestOracleGoType checks the Oracle types that are not a plain NUMBER or
// text.
func TestOracleGoType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		typ      string
		nullable bool
		want     string
	}{
		{"binary_float", false, "float32"},
		{"binary_float", true, "sql.NullFloat64"},
		{"binary_double", false, "float64"},
		{"number(0,0)", false, "int"},
		{"integer", false, "int64"},
		{"integer", true, "sql.NullInt64"},
		{"boolean", false, "bool"},
		{"boolean", true, "sql.NullBool"},
		{"interval day(2) to second(6)", false, "time.Duration"},
		{"interval day(2) to second(6)", true, "sql.Null[time.Duration]"},
		{"interval year(2) to month", false, "any"},
		{"json", true, "sql.NullString"},
		{"vector", false, "any"},
		{"vector(3, float32)", false, "any"},
		{"xmltype", false, "string"},
		{"urowid", false, "string"},
	}
	for _, test := range tests {
		d, err := xo.ParseType(test.typ, "oracle")
		if err != nil {
			t.Fatal(err)
		}
		d.Nullable = test.nullable
		got, _, err := OracleGoType(d, "northwind", "int", "uint")
		if err != nil {
			t.Errorf("%s: %v", test.typ, err)
			continue
		}
		if got != test.want {
			t.Errorf("%s (nullable %v) maps to %s, want %s", test.typ, test.nullable, got, test.want)
		}
	}
}

// TestMysqlGoType checks the MySQL types whose values a round trip of the
// a_bit_of_everything example reads and writes.
func TestMysqlGoType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		typ      string
		prec     int
		nullable bool
		want     string
	}{
		{"bit", 1, false, "[]byte"},
		{"bit", 16, true, "[]byte"},
		{"json", 0, false, "json.RawMessage"},
		{"json", 0, true, "sql.Null[json.RawMessage]"},
		{"geometry", 0, false, "[]byte"},
		{"geomcollection", 0, true, "[]byte"},
		{"vector", 3, false, "[]byte"},
		{"tinyint", 1, false, "bool"},
	}
	for _, test := range tests {
		d := xo.Type{Type: test.typ, Prec: test.prec, Nullable: test.nullable}
		got, _, err := MysqlGoType(d, "a", "int", "uint")
		if err != nil {
			t.Errorf("%s: %v", test.typ, err)
			continue
		}
		if got != test.want {
			t.Errorf("%s(%d) (nullable %v) maps to %s, want %s", test.typ, test.prec, test.nullable, got, test.want)
		}
	}
}

// TestPostgresGoType checks the PostgreSQL types, with each array as the Go
// slice that pgx reads and writes.
func TestPostgresGoType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		typ      string
		array    bool
		nullable bool
		want     string
	}{
		{"integer", true, false, "[]int"},
		{"smallint", true, false, "[]int16"},
		{"bigint", true, false, "[]int64"},
		{"text", true, false, "[]string"},
		{"int8range", false, false, "string"},
		{"tstzrange", false, true, "sql.NullString"},
		{"datemultirange", false, false, "string"},
		{"box", false, false, "string"},
		{"macaddr8", false, true, "sql.NullString"},
		{"tsvector", false, false, "string"},
		{"pg_lsn", false, false, "string"},
		{"time without time zone", false, false, "string"},
		{"time with time zone", false, true, "sql.NullString"},
		{"bit", false, false, "string"},
		{"bit varying", false, true, "sql.NullString"},
		{"uuid", false, false, "uuid.UUID"},
		{"uuid", false, true, "sql.Null[uuid.UUID]"},
		{"timestamp with time zone", true, false, "[]time.Time"},
		{"uuid", true, true, "[]uuid.UUID"},
		{"inet", true, false, "[]string"},
		{"a_enum", true, false, "[]string"},
		{"hstore", false, true, "sql.NullString"},
	}
	for _, test := range tests {
		d := xo.Type{Type: test.typ, IsArray: test.array, Nullable: test.nullable}
		got, _, err := PostgresGoType(d, "public", "int", "uint")
		if err != nil {
			t.Errorf("%s: %v", test.typ, err)
			continue
		}
		if got != test.want {
			t.Errorf("%s (array %v, nullable %v) maps to %s, want %s", test.typ, test.array, test.nullable, got, test.want)
		}
	}
}

// TestFoldsUpper checks that a database that keeps a name that was not quoted
// in upper case gives the name in lower case, and quotes a name that has an
// upper case letter, and that another database keeps the name as it is.
func TestFoldsUpper(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		driver string
		folds  bool
		in     string
		name   string
		db     string
		quote  bool
	}{
		{"oracle", true, "PRODUCT_ID", "product_id", "PRODUCT_ID", false},
		{"firebirdsql", true, "PRODUCT_ID", "product_id", "PRODUCT_ID", false},
		{"hdb", true, "SALES_BY_YEAR", "sales_by_year", "SALES_BY_YEAR", false},
		{"hdb", true, "MixedCase", "MixedCase", "MixedCase", true},
		{"postgres", false, "PRODUCT_ID", "PRODUCT_ID", "PRODUCT_ID", true},
		{"postgres", false, "product_id", "product_id", "product_id", false},
		// a reserved word is quoted, in the case that the database keeps
		{"firebirdsql", true, "YEAR", "year", "YEAR", true},
		{"postgres", false, "year", "year", "year", false},
		{"postgres", false, "select", "select", "select", true},
		{"oracle", true, "SELECT", "select", "SELECT", true},
	} {
		ctx := context.WithValue(context.Background(), xo.DriverKey, test.driver)
		if b := FoldsUpper(ctx); b != test.folds {
			t.Errorf("%s: FoldsUpper = %t, want %t", test.driver, b, test.folds)
		}
		n := name(ctx, test.in)
		if n != test.name {
			t.Errorf("%s: name(%q) = %q, want %q", test.driver, test.in, n, test.name)
		}
		if s := DBName(ctx, n); s != test.db {
			t.Errorf("%s: DBName(%q) = %q, want %q", test.driver, n, s, test.db)
		}
		if q := NeedsQuote(ctx, n); q != test.quote {
			t.Errorf("%s: NeedsQuote(%q) = %t, want %t", test.driver, n, q, test.quote)
		}
	}
}

// TestNewIndex checks that the index of a primary key is unique, though a
// database does not mark it so.
func TestNewIndex(t *testing.T) {
	t.Parallel()
	ctx := context.WithValue(context.Background(), xo.DriverKey, "hdb")
	for _, test := range []struct {
		in              dbmeta.Index
		unique, primary bool
	}{
		{dbmeta.Index{Name: "PK_CUSTOMERS", Primary: true}, true, true},
		{dbmeta.Index{Name: "pk", Unique: true, Primary: true}, true, true},
		{dbmeta.Index{Name: "CUSTOMERS_CITY_IDX"}, false, false},
		{dbmeta.Index{Name: "u", Unique: true}, true, false},
	} {
		ix := newIndex(ctx, test.in)
		if ix.IsUnique != test.unique || ix.IsPrimary != test.primary {
			t.Errorf("%s: unique %t primary %t, want %t %t", test.in.Name, ix.IsUnique, ix.IsPrimary, test.unique, test.primary)
		}
	}
	if ix := newIndex(ctx, dbmeta.Index{Name: "PK_CUSTOMERS"}); ix.IndexName != "pk_customers" {
		t.Errorf("name = %q, want pk_customers", ix.IndexName)
	}
}

// TestFillsItself checks which columns the database fills when an insert
// leaves them out.
func TestFillsItself(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		in   dbmeta.Column
		want bool
	}{
		{"identity", dbmeta.Column{Identity: sql.Null[string]{V: "ALWAYS", Valid: true}}, true},
		{"serial", dbmeta.Column{OwnedSequence: sql.Null[string]{V: "authors_author_id_seq", Valid: true}}, true},
		{"duckdb", dbmeta.Column{Default: sql.Null[string]{V: "nextval('authors_author_id_seq')", Valid: true}}, true},
		{"literal", dbmeta.Column{Default: sql.Null[string]{V: "nextval(", Valid: true}, DefaultIsLiteral: sql.Null[bool]{V: true, Valid: true}}, false},
		{"plain", dbmeta.Column{Default: sql.Null[string]{V: "2000", Valid: true}}, false},
	} {
		if got := fillsItself(test.in); got != test.want {
			t.Errorf("%s: got %t, want %t", test.name, got, test.want)
		}
	}
}

// TestDriverTypes checks that a type that only the driver scans maps to the
// Go type of the driver, and that another type takes the mapping of the
// family.
func TestDriverTypes(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		driver   string
		typ      string
		nullable bool
		want     string
	}{
		{"hdb", "DECIMAL", false, "hdb.Decimal"},
		{"hdb", "decimal(19,4)", true, "hdb.NullDecimal"},
		{"hdb", "SMALLDECIMAL", false, "hdb.Decimal"},
		{"hdb", "INTEGER", false, "int"},
		{"hdb", "NVARCHAR", true, "sql.NullString"},
		{"oracle", "TIMESTAMP WITH TIME ZONE", false, "oracle.TimestampTZ"},
		{"oracle", "timestamp(6) with time zone", true, "sql.Null[oracle.TimestampTZ]"},
		{"oracle", "vector(3, float32)", false, "oracle.Vector"},
		{"oracle", "vector(*, *, sparse)", true, "oracle.Vector"},
		{"oracle", "timestamp with local time zone", false, "oracle.TimestampTZ"},
		{"oracle", "timestamp(6)", false, "time.Time"},
		{"oracle", "VECTOR", true, "oracle.Vector"},
		{"duckdb", "varchar[]", false, "[]any"},
		{"duckdb", "varchar", false, "string"},
		{"duckdb", "any", true, "any"},
		{"postgres", "numeric", false, "float64"},
	} {
		ctx := context.WithValue(context.Background(), xo.DriverKey, test.driver)
		f, err := GoTypeFor(ctx)
		if err != nil {
			t.Fatal(err)
		}
		// dbmeta gives an array as the type of its element, marked as an array
		typ, array := strings.CutSuffix(test.typ, "[]")
		got, _, err := f(xo.Type{Type: typ, IsArray: array, Nullable: test.nullable}, "public", "int", "uint")
		if err != nil {
			t.Fatal(err)
		}
		if got != test.want {
			t.Errorf("%s %s: got %q, want %q", test.driver, test.typ, got, test.want)
		}
	}
}

// TestSqliteFuncType checks the type of a column of a SQLite query that is
// a call of a function whose result has one type.
func TestSqliteFuncType(t *testing.T) {
	t.Parallel()
	query := []string{
		"SELECT count(*), count(*) AS n, avg(year) mean, sum(year) AS s,",
		`  LENGTH(title) AS "len", title, length(max(title)) longest, max(length(title)) AS m`,
		"FROM books",
	}
	for _, test := range []struct {
		name, want string
	}{
		{"count(*)", "integer"},
		{"n", "integer"},
		{"mean", "real"},
		{"s", ""},
		{"len", "integer"},
		{"title", ""},
		{"max(year)", ""},
		{"longest", "integer"},
		{"m", ""},
	} {
		if got := sqliteFuncType(test.name, query); got != test.want {
			t.Errorf("%s: got %q, want %q", test.name, got, test.want)
		}
	}
}

// TestMacroDef checks the statement that makes a DuckDB macro, from its body
// and its parameters in order.
func TestMacroDef(t *testing.T) {
	t.Parallel()
	params := []dbmeta.RoutineParameter{
		{RoutineID: sql.Null[string]{V: "7", Valid: true}, Name: sql.Null[string]{V: "b", Valid: true}, Ordinal: 2},
		{RoutineID: sql.Null[string]{V: "7", Valid: true}, Name: sql.Null[string]{V: "a", Valid: true}, Ordinal: 1},
		{RoutineID: sql.Null[string]{V: "8", Valid: true}, Name: sql.Null[string]{V: "c", Valid: true}, Ordinal: 1},
	}
	got := macroDef("add", "7", "a + b", params)
	if want := "CREATE MACRO add(a, b) AS a + b"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
