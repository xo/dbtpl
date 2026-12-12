# About

The northwind example generates code for Microsoft's Northwind sample
database on nine databases: PostgreSQL, MySQL, MariaDB, SQL Server, Oracle,
SQLite3, DuckDB, Firebird and SAP HANA (D017).
The database is the northwind fixture of [dbmeta][dbmeta], which `dbrun`
builds. It has 13 tables, 16 views and 7 routines on SQL Server, with the
same database converted for each of the others.

## Running the example

Start each database under `dbrun` and build the fixture on it. `-a` builds
the fixture again, `-b` builds dbtpl first, and `-d` picks the databases:

```sh
export DBMETA_OWNER_NAME=dbtpl
dbrun start postgres mysql mariadb sqlserver oracle firebird hana
./gen.sh -a -b
```

`gen.sh` takes the URL of each database from `dbrun dsn`. On Oracle and SAP
HANA the fixture is the schema `northwind`, which `gen.sh` passes with `-s`.
Firebird has no schema, so the fixture is in the database of `dbrun`.

The driver of SAP HANA is linked only with the build tag `hdb`. `-b` builds
dbtpl with it, and `gen.sh` builds the program with it. `dbrun fixture`
applies the fixture with usql, and usql has the driver of SAP HANA only when
it is built with the tag `saphana`.

On PostgreSQL and SAP HANA the program also calls the table function
`ten_most_expensive_products`, which returns its rows (D020).

The fixture also has a schema named `hr`, with the kinds of object that
Northwind lacks. The example does not generate it, because it holds types
that a user defines, such as a composite type on PostgreSQL, a collection
type on Oracle and an alias type on SQL Server. dbtpl writes a Go type name
for each of them, and the program that uses the code supplies the type.

[dbmeta]: https://github.com/xo/dbmeta
