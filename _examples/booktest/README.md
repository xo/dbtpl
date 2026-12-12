# About

The booktest example generates code for a small schema of authors and books,
and for one query, on seven databases. Then a program uses the code to
insert, update, upsert, read and delete rows (D019).

The maintainers also use the example to compare the code that dbtpl writes
for each database, and before and after a change to a template.

| Database             | Generated code          |
| -------------------- | ----------------------- |
| DuckDB               | [duckdb](duckdb/)       |
| MariaDB              | [mariadb](mariadb/)     |
| Microsoft SQL Server | [sqlserver](sqlserver/) |
| MySQL                | [mysql](mysql/)         |
| Oracle               | [oracle](oracle/)       |
| PostgreSQL           | [postgres](postgres/)   |
| SQLite3              | [sqlite3](sqlite3/)     |

## Running the example

The database is the booktest fixture of [dbmeta][dbmeta], which `dbrun`
builds. The fixture has the tables `authors` and `books`, with no rows. Start
each database under `dbrun` and build the fixture on it. `-a` builds the
fixture again, `-b` builds dbtpl first, and `-d` picks the databases:

```sh
export DBMETA_OWNER_NAME=dbtpl
dbrun start mysql mariadb sqlserver oracle
./gen.sh -a -b
```

`gen.sh` takes the URL of each server from `dbrun dsn`. On PostgreSQL, MySQL,
MariaDB and SQL Server the fixture is the database `booktest`. On Oracle it is
the user `booktest`, which has the password of the administrator. On SQLite
and DuckDB it is the file `booktest.db` or `booktest.duckdb`, beside the file
of `dbrun`.

`gen.sh` runs the program after it generates the code of every database,
because the program links all of it. Each run needs the fixture built again,
because the program inserts rows with fixed ISBNs.

## The files

The files in `sql/` hold the query of each database. dbmeta took the schema
files from them for the fixture. The fixture of DuckDB is converted from the
PostgreSQL file.

## Differences between the databases

- The tags of a book are an array on PostgreSQL and DuckDB, and text on the
  others. DuckDB reads an array as `[]any` (D018).
- `say_hello` is a function on PostgreSQL, MySQL, MariaDB and Oracle, and a
  procedure on SQL Server. On DuckDB it is a macro, which has no types, so
  dbtpl writes no func for it. SQLite has none.
- On Oracle the time a book is available is a `TIMESTAMP WITH TIME ZONE`,
  which reads as `oracle.TimestampTZ` and keeps the time zone (D018).

[dbmeta]: https://github.com/xo/dbmeta
