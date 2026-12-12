# D019. The booktest example reads the booktest fixture of dbmeta

Status: Decided.

The maintainers decided on 2026-12-12 that the booktest example runs on every
database that the booktest fixture of dbmeta has. Before, `gen.sh` made its
own user and database on five databases and applied the files in `sql/`.

## The fixture

dbmeta v0.55.4 added `dbrun fixture booktest`, from the schema files of this
example (dbmeta D317). It runs on PostgreSQL, MySQL, MariaDB, SQL Server,
Oracle, SQLite and DuckDB. The tables have no rows, because the program
inserts its own.

The fixture differs from the old files in three ways:

1. On MySQL and MariaDB the foreign key is a table constraint named
   `books_author_id_fkey`, because they ignore a `REFERENCES` on a column.
2. On SQL Server the tables are in the schema `dbo` of the database
   `booktest`, where they were in the schema `booktest`.
3. DuckDB had no file. Its fixture is converted from the PostgreSQL file,
   with a sequence for each key, an enum and a macro for `say_hello`.

## What changed in dbtpl

- `gen.sh` takes each URL from `dbrun dsn` and builds the fixture with
  `dbrun fixture booktest`. It generates the code of every database first,
  then builds the program once and runs it on each database.
- The program has a `-type` flag, and each database has a file that
  registers its code, as in the northwind example (D017).
- MariaDB and DuckDB have a program file and a query in `sql/`.
- A column whose default reads a sequence, as `nextval('s')` does on DuckDB,
  is a column that the database fills. An insert leaves it out.
  `TestFillsItself` checks it.
- An array on DuckDB is `[]any` (D018).
- On Oracle, the upsert writes `MERGE INTO`, puts the condition after `ON`
  in parentheses, and has no semicolon at the end. Oracle refused each of
  the old forms, so the program had the upsert in a comment. It now runs.
  The examples on Oracle were generated again, and only the text of each
  MERGE changed.

## What runs

On 2026-12-12 the program ran on each of the seven databases, on PostgreSQL
19, MySQL 26.10, MariaDB 13.1, SQL Server 2025, Oracle 26ai, SQLite and
DuckDB. On each it inserted, updated, upserted, searched and deleted, and
called `say_hello` where it is a function or a procedure. On Oracle the time
a book is available kept the time zone that the program gave it.

MariaDB uses the profile of MySQL, which is tested. The profile of DuckDB
moved to tested in D021.
