# Dialects

dbmeta says what a database holds. It does not say how to write an INSERT or
an upsert for it. The `dialect` package holds that, as one `Profile` for each
dialect. A template asks the profile, and never tests the name of a
database, so a new database needs one row in `dialect/dialect.go` and no
change to a template (D003).

[DATABASES.md](DATABASES.md) lists the profile of every database that dbtpl
links.

## The fields of a profile

| Field | What it decides |
| --- | --- |
| `Family` | The Go type mapping, and the SQL the templates write. |
| `Insert` | How `Insert` reads back a key that the database made. |
| `Upsert` | The statement of `Upsert`, or no `Upsert` method. |
| `Qualify` | Whether a table name is written with its schema. |
| `QuoteOpen`, `QuoteClose` | How a name is quoted. |
| `Call`, `Func` | How a procedure and a function are called. |
| `TableFunc` | How a function that returns a table is called, or empty where the database has none (D020). |
| `View`, `TempView` | How query mode learns the columns of a query (D005). |
| `Identity`, `CreateSequence` | How a script of the `createdb` template writes a column that the database numbers, and whether it makes a sequence first (D032). |
| `CreateEnum` | Whether a script makes an enum with `CREATE TYPE` (D032). |
| `SelfKeyLast` | Whether a script writes a foreign key to its own table after the primary key (D032). |
| `RoutineHead` | Whether a script writes the head of a routine, because the catalog holds only its body (D032). |
| `Numbered` | Whether a parameter is `$1` in place of the form dbmeta gives. |
| `Types`, `Import` | The types that only the driver scans, and the package of the driver that holds their Go types. The key `[]` is any array (D018). |
| `Tier` | How far the generated code was checked. |

## The families

A family is a group of databases whose SQL and Go types the generator writes
the same way.

- `postgres`: PostgreSQL, CockroachDB, CrateDB, Redshift and QuestDB.
- `mysql`: MySQL, MariaDB, TiDB, Vitess and SingleStore.
- `sqlite3`: SQLite3, libSQL and rqlite.
- `sqlserver`: Microsoft SQL Server.
- `oracle`: Oracle Database.
- `generic`: every other database. The generator writes standard SQL and maps
  a type by its standard name, in `loader.GenericGoType`.

A product that speaks the protocol of another keeps its own profile, because
its SQL differs. Redshift speaks the PostgreSQL protocol and has no
`ON CONFLICT`, so its upsert is a `MERGE`.

## The insert modes

| Mode | Statement |
| --- | --- |
| `returning` | `INSERT ... RETURNING key`, and the row is scanned. |
| `then-return` | `INSERT ... THEN RETURN key`, the GoogleSQL form of Spanner. |
| `last-insert-id` | `INSERT`, then `sql.Result.LastInsertId`. |
| `scope-identity` | `INSERT`, then `SELECT SCOPE_IDENTITY()`. |
| `returning-into` | `INSERT ... RETURNING key INTO :n`, with an output parameter. |
| none | `INSERT`, and no key is read back. |

With none, `Insert` still writes the row. When the database makes the key,
`Insert` reads the key again by a unique index of the table. When the table
has no such index, the key field of the struct stays zero (D022).

## The upsert modes

| Mode | Statement |
| --- | --- |
| `on-conflict` | `INSERT ... ON CONFLICT (key) DO UPDATE SET ...` |
| `on-duplicate-key` | `INSERT ... ON DUPLICATE KEY UPDATE ...` |
| `merge` | `MERGE INTO t USING (...) AS s ON ... WHEN MATCHED ... WHEN NOT MATCHED ...` |
| `update-or-insert` | `UPDATE OR INSERT INTO t (...) VALUES (...) MATCHING (key)`, on Firebird |
| `upsert-with-primary-key` | `UPSERT t (...) VALUES (...) WITH PRIMARY KEY`, on SAP HANA |
| none | No `Upsert` method is generated. |

A product that cannot upsert has no `Upsert` method, so that a program that
calls one does not build. A method that fails at run time was the other
choice, and it hides the gap until the program runs.

## The tiers

- `tested`: the booktest example in `_examples` was generated against the
  database, built and run. The first five were run again after the move to
  dbmeta (D010). DuckDB joined them when booktest moved to the fixture of
  dbmeta (D021). MariaDB uses the profile of MySQL.
- `provisional`: dbmeta reads the database and the profile says how to write
  its SQL, and nobody ran the booktest example against it.

A profile moves to `tested` when the booktest example runs against the
database and the result is recorded in a decision.

## Adding a dialect

1. Check that dbmeta has a model for it and that `usql` links its driver.
2. Add the driver to the list in `internal/drivers/gen.go` and run
   `go generate ./internal/drivers`. That writes the driver file and the
   table in [DATABASES.md](DATABASES.md).
3. Add a profile to `dialect/dialect.go`, from the documentation of the
   product. Leave `Insert` or `Upsert` empty when the product has no such
   statement. Do not borrow the statement of another product.
4. If the type names of the product are not in `loader.GenericGoType`, add
   them, with a case in `loader/loader_test.go`. If the driver gives a type
   that `database/sql` cannot convert to the Go type of the mapping, map it
   to the type of the driver with `Types` and `Import`, with a case in
   `TestDriverTypes` (D018).
5. Run `go test ./...`.
