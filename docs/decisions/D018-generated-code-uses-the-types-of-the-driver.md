# D018. Generated code uses the types of the driver where it must

Status: Decided.

The maintainers decided on 2026-12-12 that generated code uses a type of the
database's own driver where the driver gives a value that `database/sql`
cannot convert to the Go type of the mapping. Before, every column mapped to
a type of the standard library or to a named type in the schema.

## The fields of the profile

A profile has two new fields, `Types` and `Import`.

- `Types` maps the name of a type of the database, in lower case and with no
  length, to a `DriverType`. A `DriverType` has the Go type, its zero value
  and the Go type that holds a NULL.
- `Import` is the package of the driver that holds those Go types, after its
  alias and a space.

`loader.GoTypeFor` reads `Types` before the mapping of the family, so a type
that `Types` does not name maps as it did before. The header of each file
imports `Import`, and goimports removes it from a file that does not use it.
A template still does not test the name of the database (D003).

## SAP HANA

go-hdb gives a `DECIMAL` as a type of its own, and `database/sql` cannot
convert it to the `float64` that the generic mapping gives. The profile of
HANA maps `decimal` and `smalldecimal` to `hdb.Decimal`, and to
`hdb.NullDecimal` when the column can be NULL. Both are in
`github.com/SAP/go-hdb/driver`, imported as `hdb`. `TestDriverTypes` checks
the mapping.

go-hdb reads a LOB into `[]byte` and `sql.NullString`, so a LOB needs no type
of the driver.

## Oracle

The driver binds a `time.Time` as a `TIMESTAMP`, which Oracle reads in the
time zone of the session. The profile of Oracle maps a `TIMESTAMP WITH TIME
ZONE` and a `TIMESTAMP WITH LOCAL TIME ZONE` to `oracle.TimestampTZ`, and to
`sql.Null[oracle.TimestampTZ]` when the column can be NULL. Both are in
`github.com/xo/oracle`, imported as `oracle`. The driver binds this type with
its time zone, so Oracle stores the right instant. A `TIMESTAMP WITH TIME
ZONE` also keeps the zone. A length in the name, as in `timestamp(6) with
time zone`, does not change the mapping.

A `VECTOR` maps to `oracle.Vector`, both when it can be NULL and when it
cannot, because an empty `oracle.Vector` reads and binds a NULL. The driver
binds a slice as an array, which Oracle allows only in PL/SQL, so a slice
does not write a vector. `oracle.CreateVector` makes one from a slice.

From dbmeta v0.55.7 the type gives the dimensions and the format, as
`VECTOR(3, FLOAT32)`. The Go type is still `oracle.Vector`, for the reason
above. The CREATE script now writes the whole type.

Before, the a_bit_of_everything example turned each of these times and
vectors into the type of the driver itself. The generated types now do it.

## DuckDB

The generic mapping gave `[]byte` for an array, which the DuckDB driver can
neither read nor write. The driver reads a `LIST` as `[]any` and writes a
slice as a `LIST`. The key `[]` of `Types` is any array, and the profile of
DuckDB maps it to `[]any`. The driver has a type, `Composite`, that reads a
list into a typed slice, but code cannot set its value, so it cannot write
one.

## A fault that this found

The header of a file wrote an import with an alias without the alias. The
templates run in yaegi, and yaegi got the assignment
`alias, pkg = pkg[:i], strings.TrimSpace(pkg[i:])` wrong. `--go-import` with
an alias had the same fault. The templates now split the import with
`strings.Cut`. `TestGenerateSQLite` generates code with `--go-import` and an
alias, and checks that the file keeps the alias.

## What ran

On 2026-12-12 the northwind example read product 16 and category 1 on SAP
HANA 2.00.088. The unit price of a product is a `DECIMAL`.

On the same day the a_bit_of_everything example wrote and read every type on
Oracle 26ai, and the booktest example ran on Oracle and DuckDB (D019).
