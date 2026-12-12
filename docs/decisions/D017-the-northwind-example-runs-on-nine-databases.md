# D017. The northwind example runs on nine databases

Status: Decided.

The maintainers decided on 2026-12-12 that the northwind example runs on each
database that the northwind fixture of dbmeta supports. That is PostgreSQL,
MySQL, MariaDB, SQL Server, Oracle, SQLite3, DuckDB, Firebird and SAP HANA.
It ran on five before.

## How the example runs

`gen.sh` takes the URL of each database from `dbrun dsn`. MariaDB has the
URL of MySQL, so the program takes the database with `-type`, and each
database has a file that registers its code. The driver of SAP HANA is linked
only with the build tag `hdb`, so `gen.sh` builds the program, and `-b`
builds dbtpl, with that tag. `dbrun fixture northwind hana` needs a usql that
was built with the tag `saphana`.

## What changed in dbtpl

The new databases found three faults in the loader.

- A database that keeps a name that was not quoted in upper case now gives
  the name in lower case, as Oracle always did. This was only for Oracle. It
  now holds for every database that dbmeta says folds a name to upper case:
  Oracle, Firebird, SAP HANA, Exasol, Snowflake and Avatica. On Firebird a
  table was the type `PRODUCT` with the field `PRODUCTID`, and it is now
  `Product` with `ProductID`. `loader.FoldsUpper` says which databases do
  this. `TestFoldsUpper` checks it.
- The index of a primary key is unique, even where dbmeta does not mark it
  so. dbmeta before v0.55.5 did not mark it on SAP HANA, and a foreign key on
  HANA called a lookup that returns a slice, so the code did not build.
  `TestNewIndex` checks it.
- A Firebird `BLOB SUB_TYPE 1`, a text blob, maps to `string`, and any other
  sub type maps to `[]byte`. They mapped to a named type that did not exist.
  `TestGenericGoType` checks it.

The names on Oracle do not change. The examples on the other five databases
were generated again, and their code did not change.

## What runs

On 2026-12-12 the program read product 16 and category 1 on each of the nine
databases. A category has a text LOB and a binary LOB. On SAP HANA a
`DECIMAL` reads as the type of go-hdb (D018). From dbmeta v0.55.5, dbmeta
gives the columns of the table that a table function of HANA returns. From
D020 the example has the seven table functions of HANA, and they return
their rows.
