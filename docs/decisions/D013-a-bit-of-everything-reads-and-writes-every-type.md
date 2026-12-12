# D013. a_bit_of_everything reads and writes every type

Status: Decided.

The maintainers decided on 2026-12-12 that the `a_bit_of_everything` example
holds every type of the current release of each database. The example also
reads each type and writes it back, so a type that only compiles does not
pass.

The table `a_bit_of_everything` has a NOT NULL column and a nullable column
for each type. A file `sql/<database>_data.sql` puts two rows in the
table: one with every column set, and one with the nullable columns NULL.

`roundtrip.go` in the example reads every row into the generated type. It
inserts each row again from the fields of that type, and checks that each
row then appears twice. On 2026-12-12 the round trip passed on these
releases:

| Database | Release | Columns |
| --- | --- | --- |
| PostgreSQL | 19.0 | 128 |
| MySQL | 26.10.0 | 90 |
| SQL Server | 2025 | 69 |
| Oracle | 26ai (23.26.4) | 68 |
| SQLite3 | the release that modernc.org/sqlite links (D016) | 60, and 12 in a STRICT table |

## The types that were added

- PostgreSQL: the geometric types, `cidr`, `macaddr`, `macaddr8`, `tsquery`,
  `tsvector`, `jsonpath`, `pg_lsn`, `pg_snapshot`, the ranges and multiranges,
  and an integer array and a text array.
- MySQL: `DOUBLE`, the spatial types, and `VECTOR`.
- SQL Server: `GEOGRAPHY`, `GEOMETRY`, `HIERARCHYID`, `JSON`, `ROWVERSION`,
  `SQL_VARIANT`, `SYSNAME`, `UNIQUEIDENTIFIER` and `VECTOR`.
- Oracle: `BINARY_FLOAT`, `BINARY_DOUBLE`, `BOOLEAN`, the two `INTERVAL`
  types, `JSON`, `UROWID` and `VECTOR`.
- SQLite3: a STRICT table, with the types `INT`, `INTEGER`, `REAL`, `TEXT`,
  `BLOB` and `ANY`.

`ROWVERSION` and `SYSNAME` have only a NOT NULL column. A table holds one
`ROWVERSION`, which the database sets. A `SYSNAME` is NOT NULL unless the
column says NULL. The example leaves out `LONG` and `LONG RAW`, which Oracle
keeps only for old code and allows once in a table, and `BFILE`, which needs a
directory on the server.

## The Go types that changed

The round trip found these types wrong. Each one failed to read or to write a
value. Generated code that used the old type changes when it is generated
again.

| Database | Type | Was | Is |
| --- | --- | --- | --- |
| PostgreSQL | `bit`, `bit varying` | `uint8`, `[]byte` | `string` |
| PostgreSQL | `time`, `timetz` | `time.Time` | `string` |
| MySQL | `BIT` | `bool` or an unsigned integer | `[]byte` |
| MySQL | a nullable `JSON` | `json.RawMessage` | `sql.Null[json.RawMessage]` |
| Oracle | `XMLTYPE` | `[]byte` | `string` |
| SQLite3 | `TIME WITH TIMEZONE`, `TIME WITHOUT TIMEZONE` | `Time` | `string` |

- The PostgreSQL driver gives a bit string and a time of day as text. A
  `uint8` cannot hold a `bit(16)`, and the driver cannot write a `uint8` to a
  bit column.
- The MySQL driver gives a `BIT` as its bytes, which `database/sql` cannot
  convert to a bool or an integer.
- `database/sql` cannot scan NULL into a type named for `[]byte`, such as
  `json.RawMessage`.
- Oracle does not convert a `RAW` to an `XMLTYPE`.
- A time of day has no date, so the generated `Time` of SQLite cannot parse
  it.

The new types that had no mapping got one. Most of them map to the text that
the driver gives. These map to `any`, because the driver gives a value of a
type of its own:

- the SQL Server `SQL_VARIANT`
- the Oracle `INTERVAL YEAR TO MONTH`
- the Oracle `VECTOR`, whose format the type name does not give

The Oracle `INTERVAL DAY TO SECOND` maps to `time.Duration`.

## What a user must do for Oracle

The Oracle driver binds two kinds of value only through a type of its own.
Generated code does not import the driver, so the example does this in
`oracle.go`:

- A vector binds through `oracle.CreateVector`. The driver binds a slice as
  an array, which Oracle allows only in PL/SQL.
- A `time.Time` binds as a `TIMESTAMP`, which Oracle reads in the time zone
  of the session. To keep the time zone, a value for a `TIMESTAMP WITH TIME
  ZONE` or a `TIMESTAMP WITH LOCAL TIME ZONE` binds as `oracle.TimestampTZ`.
  D018 later made it the generated type, so `oracle.go` no longer turns it.

D018 later also made `oracle.Vector` the generated type of a vector.
