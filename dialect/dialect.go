// Package dialect holds what the code generator knows about the SQL that each
// database accepts.
//
// dbmeta reads the metadata of a database and says nothing about how to write
// an INSERT or an upsert for it. This package holds that knowledge, one
// [Profile] for each dialect that dburl names. A template asks a profile
// rather than testing the name of a database, so that a new database needs a
// row here and no change to a template.
package dialect

import (
	"slices"
	"strconv"

	"github.com/xo/dbmeta"
)

// Family is the group of databases whose SQL and Go types the generator
// writes the same way.
type Family string

// Families.
const (
	// Postgres is PostgreSQL and the databases that speak its protocol.
	Postgres Family = "postgres"
	// MySQL is MySQL, MariaDB and the databases that speak their protocol.
	MySQL Family = "mysql"
	// SQLite3 is SQLite and the databases built on it.
	SQLite3 Family = "sqlite3"
	// SQLServer is Microsoft SQL Server.
	SQLServer Family = "sqlserver"
	// Oracle is Oracle Database.
	Oracle Family = "oracle"
	// Generic is every other database. The generator writes standard SQL for
	// it and maps its types by their standard names.
	Generic Family = "generic"
)

// Insert is how a generated INSERT learns the key that the database made.
type Insert string

// Insert modes.
const (
	// InsertNone runs the INSERT, which returns no key. Where the table has a
	// unique index on other columns, the insert reads the key again by them,
	// and otherwise the key field stays zero (D022).
	InsertNone Insert = ""
	// InsertReturning appends RETURNING to the INSERT and scans the row.
	InsertReturning Insert = "returning"
	// InsertThenReturn appends THEN RETURN, which is the GoogleSQL form that
	// Spanner reads.
	InsertThenReturn Insert = "then-return"
	// InsertLastID reads the key from [database/sql.Result.LastInsertId].
	InsertLastID Insert = "last-insert-id"
	// InsertScopeIdentity selects SCOPE_IDENTITY after the INSERT.
	InsertScopeIdentity Insert = "scope-identity"
	// InsertReturningInto binds an output parameter with RETURNING ... INTO.
	InsertReturningInto Insert = "returning-into"
)

// Upsert is the statement that inserts a row or updates the row that has the
// same key.
type Upsert string

// Upsert modes.
const (
	// UpsertNone says the database has no upsert, and no upsert method is
	// generated.
	UpsertNone Upsert = ""
	// UpsertOnConflict is INSERT ... ON CONFLICT (key) DO UPDATE.
	UpsertOnConflict Upsert = "on-conflict"
	// UpsertOnDuplicateKey is INSERT ... ON DUPLICATE KEY UPDATE.
	UpsertOnDuplicateKey Upsert = "on-duplicate-key"
	// UpsertMerge is a MERGE statement.
	UpsertMerge Upsert = "merge"
	// UpsertUpdateOrInsert is UPDATE OR INSERT ... MATCHING (key), which
	// Firebird reads (D024).
	UpsertUpdateOrInsert Upsert = "update-or-insert"
	// UpsertWithPrimaryKey is UPSERT ... WITH PRIMARY KEY, which SAP HANA
	// reads (D024).
	UpsertWithPrimaryKey Upsert = "upsert-with-primary-key"
)

// Tier says how far the generator is known to work against a database.
type Tier string

// Tiers.
const (
	// Tested says the booktest example in _examples was generated against
	// the database, built and run.
	Tested Tier = "tested"
	// Provisional says the generator reads the database through dbmeta and
	// writes SQL that the profile describes, and no test has built the result.
	Provisional Tier = "provisional"
)

// Profile is what the generator knows about one dialect.
type Profile struct {
	// Dialect is the dbmeta dialect, which is the dburl dialect.
	Dialect dbmeta.Dialect
	// Family selects the Go type mapping and the SQL syntax of the
	// generator.
	Family Family
	// Insert is how a generated INSERT reads back a key the database made.
	Insert Insert
	// Upsert is the upsert statement, if any.
	Upsert Upsert
	// Qualify says that a table name is written with its schema.
	Qualify bool
	// Quote opens and closes a quoted name.
	QuoteOpen, QuoteClose string
	// Call is the format of a call to a procedure, with the name and the
	// arguments as its two verbs. Empty when the database has none.
	Call string
	// Func is the format of a call to a function, with the name and the
	// arguments as its two verbs.
	Func string
	// TableFunc is the format of a call to a function that returns a table,
	// with the same verbs as Func. It is empty when the database has no such
	// function.
	TableFunc string
	// View says that the database can make a view from a query, which query
	// mode uses to learn the columns of the query.
	View bool
	// TempView is the keyword that makes the view temporary, such as
	// TEMPORARY. Empty when the view is made as an ordinary one and dropped.
	TempView string
	// Identity is the format of the type of a column that the database
	// numbers, in a CREATE TABLE of the createdb template. Its verbs are
	// %[1]s, the type, and %[2]s, the name of a sequence. It is empty for a
	// family that the template writes itself, and for a database that numbers
	// no column.
	Identity string
	// CreateSequence says that Identity reads a sequence, which the script
	// must make before the table.
	CreateSequence bool
	// CreateEnum says that the database makes an enum with CREATE TYPE, as
	// the postgres family does.
	CreateEnum bool
	// SelfKeyLast says that a table must name its key before a foreign key
	// that refers to the table itself, so the script writes that foreign key
	// after the key and not in the column.
	SelfKeyLast bool
	// RoutineHead says that the catalog holds only the body of a routine, so
	// the script must write its name, its parameters and its result.
	RoutineHead bool
	// TypesOnly says that the Go template writes the type of a row, and no
	// func that reads or writes a row or calls a routine.
	TypesOnly bool
	// Tier says how far the generator is known to work.
	Tier Tier
	// Numbered writes a bind parameter as $1, $2 and so on, in place of the
	// form that dbmeta gives the dialect. SQLite reads both, and dbtpl has
	// always written $1 for it, so the code it generated does not change.
	Numbered bool
	// Types are the types of the database that only its driver scans, by
	// their name in lower case. A type that Types does not name takes the
	// mapping of the family.
	Types map[string]DriverType
	// Import is the package of the driver that holds the Go types of Types,
	// after its alias and a space, as in hdb github.com/SAP/go-hdb/driver.
	Import string
}

// DriverType is the Go type of the driver that holds a type of the
// database.
type DriverType struct {
	// Go is the Go type, such as hdb.Decimal.
	Go string
	// Zero is the zero value of Go, such as hdb.Decimal{}.
	Zero string
	// Null is the Go type that holds the type when it can be NULL, such as
	// hdb.NullDecimal.
	Null string
}

// For returns the profile of the dialect. A dialect with no row gets a
// generic profile, which writes standard SQL and reads no key back.
func For(d dbmeta.Dialect) Profile {
	if p, ok := profiles[d]; ok {
		p.Dialect = d
		return p
	}
	return Profile{
		Dialect:    d,
		Family:     Generic,
		Qualify:    true,
		QuoteOpen:  `"`,
		QuoteClose: `"`,
		Func:       "SELECT %s(%s)",
		Tier:       Provisional,
	}
}

// Dialects returns every dialect that has a profile, sorted.
func Dialects() []dbmeta.Dialect {
	var v []dbmeta.Dialect
	for d := range profiles {
		v = append(v, d)
	}
	slices.Sort(v)
	return v
}

// Placeholder writes the bind parameter at position n, counting from 1, as the
// dialect writes it. A dialect that dbmeta does not know writes ?.
func (p Profile) Placeholder(n int) string {
	if p.Numbered {
		return "$" + strconv.Itoa(n)
	}
	if s, ok := p.Dialect.Placeholder(n); ok {
		return s
	}
	return "?"
}

// Quote quotes a name for the dialect.
func (p Profile) Quote(name string) string {
	return dbmeta.QuoteIdentifier(name, p.QuoteOpen, p.QuoteClose)
}

// postgres returns a profile of the PostgreSQL family.
func postgres(insert Insert, upsert Upsert, tier Tier) Profile {
	return Profile{
		Family:     Postgres,
		Insert:     insert,
		Upsert:     upsert,
		Qualify:    true,
		QuoteOpen:  `"`,
		QuoteClose: `"`,
		Call:       "CALL %s(%s)",
		Func:       "SELECT * FROM %s(%s)",
		TableFunc:  "SELECT * FROM %s(%s)",
		View:       true,
		TempView:   "TEMPORARY",
		Tier:       tier,
	}
}

// mysql returns a profile of the MySQL family.
func mysql(tier Tier) Profile {
	return Profile{
		Family:     MySQL,
		Insert:     InsertLastID,
		Upsert:     UpsertOnDuplicateKey,
		Qualify:    true,
		QuoteOpen:  "`",
		QuoteClose: "`",
		Call:       "CALL %s(%s)",
		Func:       "SELECT %s(%s)",
		View:       true,
		Tier:       tier,
	}
}

// sqlite returns a profile of the SQLite family.
func sqlite(tier Tier) Profile {
	return Profile{
		Family:     SQLite3,
		Insert:     InsertLastID,
		Upsert:     UpsertOnConflict,
		QuoteOpen:  `"`,
		QuoteClose: `"`,
		Func:       "SELECT %s(%s)",
		// A view of SQLite gives no more than the driver does, so query mode
		// asks the driver (D005).
		Tier:     tier,
		Numbered: true,
	}
}

// generic returns a profile of the generic family.
func generic(insert Insert, upsert Upsert, open, closed string, view bool) Profile {
	return Profile{
		Family:     Generic,
		Insert:     insert,
		Upsert:     upsert,
		Qualify:    true,
		QuoteOpen:  open,
		QuoteClose: closed,
		Call:       "CALL %s(%s)",
		Func:       "SELECT %s(%s)",
		TableFunc:  "SELECT * FROM %s(%s)",
		View:       view,
		Tier:       Provisional,
	}
}

// hana returns the profile of SAP HANA. go-hdb gives a decimal as a type of
// its own, which database/sql cannot convert to a float64, and its Decimal
// scans it.
func hana() Profile {
	p := generic(InsertNone, UpsertWithPrimaryKey, `"`, `"`, true)
	// a function that returns a value is called from the table DUMMY
	p.Func = "SELECT %s(%s) FROM DUMMY"
	p.Identity = "%[1]s GENERATED BY DEFAULT AS IDENTITY"
	p.Import = "hdb github.com/SAP/go-hdb/driver"
	p.Types = map[string]DriverType{
		"decimal":      {Go: "hdb.Decimal", Zero: "hdb.Decimal{}", Null: "hdb.NullDecimal"},
		"smalldecimal": {Go: "hdb.Decimal", Zero: "hdb.Decimal{}", Null: "hdb.NullDecimal"},
	}
	return p
}

// firebird returns the profile of Firebird. A SELECT needs a table, so a
// function that returns a value is called from the table RDB$DATABASE, which
// has one row.
func firebird() Profile {
	p := generic(InsertReturning, UpsertUpdateOrInsert, `"`, `"`, true)
	p.Func = "SELECT %s(%s) FROM RDB$DATABASE"
	p.Identity = "%[1]s GENERATED BY DEFAULT AS IDENTITY"
	p.SelfKeyLast = true
	p.RoutineHead = true
	return p
}

// cosmos returns the profile of Azure Cosmos DB. A container declares only the
// columns of its key, so a method cannot write the rest of a document. The
// driver also binds each parameter by name, and reads the container from its
// DSN, so a func written for the generic family does not run (D036).
func cosmos() Profile {
	p := generic(InsertNone, UpsertNone, `"`, `"`, false)
	p.TypesOnly = true
	return p
}

// duckdb returns the profile of DuckDB. The driver reads a LIST as []any, and
// writes a slice as a LIST (D018).
func duckdb() Profile {
	p := generic(InsertReturning, UpsertOnConflict, `"`, `"`, true)
	p.Types = map[string]DriverType{
		"[]": {Go: "[]any", Zero: "nil", Null: "[]any"},
	}
	// the booktest example runs on DuckDB (D021)
	// DuckDB has no identity. A column takes its default from a sequence.
	p.Identity = "%[1]s DEFAULT nextval('%[2]s')"
	p.CreateSequence = true
	p.CreateEnum = true
	p.Tier = Tested
	return p
}

// oracle returns the profile of Oracle. The driver binds a time.Time as a
// TIMESTAMP, which Oracle reads in the time zone of the session. A time with
// a time zone is the type of the driver, which binds the zone, so Oracle
// stores the right instant (D018).
func oracle() Profile {
	tz := DriverType{Go: "oracle.TimestampTZ", Zero: "oracle.TimestampTZ{}", Null: "sql.Null[oracle.TimestampTZ]"}
	return Profile{
		Family:     Oracle,
		Insert:     InsertReturningInto,
		Upsert:     UpsertMerge,
		Qualify:    true,
		QuoteOpen:  `"`,
		QuoteClose: `"`,
		Call:       "BEGIN %s(%s); END;",
		Func:       "SELECT %s(%s) FROM dual",
		TableFunc:  "SELECT * FROM TABLE(%s(%s))",
		View:       true,
		Tier:       Tested,
		Import:     "oracle github.com/xo/oracle",
		Types: map[string]DriverType{
			"timestamp with time zone":       tz,
			"timestamp with local time zone": tz,
			// the driver binds a slice as an array, so a vector is the type
			// of the driver, which binds as a VECTOR and holds a NULL too
			"vector": {Go: "oracle.Vector", Zero: "oracle.Vector{}", Null: "oracle.Vector"},
		},
	}
}

// profiles are the profiles of the dialects. The insert and upsert columns
// were checked against the documentation of each product and against two
// other models in December 2026. A product that cannot return a key or has
// no upsert says so rather than borrowing another product's statement. See
// docs/DIALECTS.md.
var profiles = map[dbmeta.Dialect]Profile{
	// PostgreSQL family.
	dbmeta.PostgreSQL:  postgres(InsertReturning, UpsertOnConflict, Tested),
	dbmeta.CockroachDB: postgres(InsertReturning, UpsertOnConflict, Provisional),
	dbmeta.CrateDB:     postgres(InsertReturning, UpsertOnConflict, Provisional),
	dbmeta.Redshift:    postgres(InsertNone, UpsertMerge, Provisional),
	dbmeta.QuestDB:     postgres(InsertNone, UpsertNone, Provisional),
	// MySQL family.
	dbmeta.MySQL:  mysql(Tested),
	dbmeta.TiDB:   mysql(Provisional),
	dbmeta.Vitess: mysql(Provisional),
	dbmeta.MemSQL: mysql(Provisional),
	// SQLite family.
	dbmeta.SQLite3: sqlite(Tested),
	dbmeta.LibSQL:  sqlite(Provisional),
	dbmeta.Rqlite:  sqlite(Provisional),
	// SQL Server.
	dbmeta.SQLServer: {
		Family:     SQLServer,
		Insert:     InsertScopeIdentity,
		Upsert:     UpsertMerge,
		Qualify:    true,
		QuoteOpen:  "[",
		QuoteClose: "]",
		Call:       "%[1]s",
		Func:       "SELECT %s(%s) AS OUT",
		TableFunc:  "SELECT * FROM %s(%s)",
		View:       true,
		Tier:       Tested,
	},
	// Oracle.
	dbmeta.Oracle: oracle(),
	// Every other product writes standard SQL.
	dbmeta.DuckDB:     duckdb(),
	dbmeta.Firebird:   firebird(),
	dbmeta.Spanner:    generic(InsertThenReturn, UpsertNone, "`", "`", true),
	dbmeta.HANA:       hana(),
	dbmeta.Vertica:    generic(InsertNone, UpsertMerge, `"`, `"`, true),
	dbmeta.Exasol:     generic(InsertNone, UpsertMerge, `"`, `"`, true),
	dbmeta.Snowflake:  generic(InsertNone, UpsertMerge, `"`, `"`, true),
	dbmeta.BigQuery:   generic(InsertNone, UpsertMerge, "`", "`", true),
	dbmeta.Databricks: generic(InsertNone, UpsertMerge, "`", "`", true),
	dbmeta.Trino:      generic(InsertNone, UpsertNone, `"`, `"`, true),
	dbmeta.Presto:     generic(InsertNone, UpsertNone, `"`, `"`, true),
	dbmeta.Avatica:    generic(InsertNone, UpsertMerge, `"`, `"`, true),
	dbmeta.ClickHouse: generic(InsertNone, UpsertNone, "`", "`", true),
	dbmeta.Databend:   generic(InsertNone, UpsertNone, "`", "`", true),
	dbmeta.Hive:       generic(InsertNone, UpsertNone, "`", "`", true),
	dbmeta.Impala:     generic(InsertNone, UpsertNone, "`", "`", true),
	dbmeta.Athena:     generic(InsertNone, UpsertNone, `"`, `"`, false),
	dbmeta.MaxCompute: generic(InsertNone, UpsertNone, "`", "`", false),
	dbmeta.Cosmos:     cosmos(),
	dbmeta.Tablestore: generic(InsertNone, UpsertNone, "`", "`", false),
}
