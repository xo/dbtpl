# D028. The chinook example runs on nine databases

Status: Decided.

The maintainers decided on 2026-12-12 that dbtpl has a chinook example in
`_examples/chinook`, in the same shape as the northwind example (D017). It
reads the chinook fixture of dbmeta (dbmeta D316), a music store with 11
tables. The example runs on the nine databases of the fixture: PostgreSQL,
MySQL, MariaDB, SQL Server, Oracle, SQLite3, DuckDB, Firebird and SAP HANA.

## How the example runs

`gen.sh` is the one of northwind with the name changed. It writes the Go
code, the CREATE script, the JSON and the YAML dump, and the Graphviz and the
Mermaid diagram (D027). Then it builds and runs the program. Each database
has a file that registers its code, as in northwind.

Firebird has no schema, so the northwind, the booktest and the chinook
fixtures share one database. The chinook example reads only its 11 tables
with `-i`, and the northwind example now leaves them out with `-e`.

## What the program does

The program reads a track, its album and its artist through the foreign
keys, the lines of an invoice, and the employee that an employee reports
to. It upserts employee 8, reads the new name back, and upserts the old
name again.

## What differs between the databases

1. The Oracle script of upstream does not quote its names, so Oracle keeps
   them in upper case, and the loader gives them in lower case (D017). The
   func is `TrackByTrackid`, and on the other databases `TrackByTrackID`.
2. The Oracle script has no index on the column `InvoiceId` of
   `InvoiceLine`, so there is no func that reads the lines of an invoice.
   The Oracle program reads two lines by their keys.
3. DuckDB refuses an upsert of a row that another row refers to, because it
   runs the upsert as a delete and an insert. The program upserts employee
   8, which no row refers to.
4. On SAP HANA a `DECIMAL` reads as the type of go-hdb (D018), and the
   program prints it through `big.Rat`.

## What ran

On 2026-12-12 the program ran with no error on SQLite3, DuckDB, PostgreSQL,
SQL Server, Oracle, Firebird and SAP HANA. On 2026-12-13 it ran with no error
on MySQL and MariaDB too.
