# About

The chinook example generates code for the Chinook sample database, a music
store, on nine databases: PostgreSQL, MySQL, MariaDB, SQL Server, Oracle,
SQLite3, DuckDB, Firebird and SAP HANA (D028). The database is the chinook
fixture of [dbmeta][dbmeta], which `dbrun` builds. It has 11 tables: artists,
albums, tracks, genres, media types, playlists, employees, customers,
invoices and invoice lines. It has no views and no routines.

## Running the example

Start each database under `dbrun` and build the fixture on it. `-a` builds
the fixture again, `-b` builds dbtpl first, and `-d` picks the databases:

```sh
export DBMETA_OWNER_NAME=dbtpl
dbrun start postgres mysql mariadb sqlserver oracle firebird hana
./gen.sh -a -b
```

`gen.sh` takes the URL of each database from `dbrun dsn`. On Oracle and SAP
HANA the fixture is the schema `chinook`, which `gen.sh` passes with `-s`.
Firebird has no schema, so the fixture shares the database of `dbrun` with
the other fixtures, and `gen.sh` reads only the 11 tables of chinook with
`-i`.

The driver of SAP HANA is linked only with the build tag `hdb`. `-b` builds
dbtpl with it, and `gen.sh` builds the program with it. `dbrun fixture`
applies the fixture with usql, and usql has the driver of SAP HANA only when
it is built with the tag `saphana`.

## What the program does

On each database the program reads a track, and its album and artist
through their foreign keys. It reads the lines of an invoice, and the
employee that an employee reports to. Then it upserts employee 8 with a new
name, reads the name back, and upserts the old name again.

The scripts of upstream are not the same on each database:

1. The Oracle script does not quote its names, so Oracle keeps them in
   upper case, and dbtpl gives `TrackByTrackid` for `TRACKID`. On the
   other databases the name is `TrackByTrackID`.
2. The Oracle script has no index on the invoice of an invoice line, so
   there is no func that reads the lines of an invoice. The Oracle program
   reads two lines by their keys.

The upsert uses employee 8, because no row refers to it. DuckDB refuses an
upsert of a row that another row refers to.

[dbmeta]: https://github.com/xo/dbmeta
