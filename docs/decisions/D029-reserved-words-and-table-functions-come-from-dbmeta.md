# D029. Reserved words and table functions come from dbmeta

Status: Decided.

The maintainers decided on 2026-12-13 that dbtpl reads two more facts from
dbmeta v0.55.8: the reserved words of a dialect, and the columns of a table
function on Oracle and SQL Server. D026 waited for both.

## Reserved words

`loader.NeedsQuote` quotes a name when `dbmeta.Dialect.Reserved` says that it
is a reserved word of the dialect. dbtpl keeps no list of its own (hard rule
1). A quoted name is written in the case that the database keeps, so the
column `year` is `"YEAR"` on Firebird. `loader.DBName` gives that name, and
the Go and createdb templates quote it through the profile.

## Table functions

dbmeta now gives the columns of a pipelined function on Oracle and of an
inline table function on SQL Server. The loader writes a func for each, which
returns one Go struct for each row. The loader still writes no func for a
function whose columns dbmeta does not give.

An attribute of an Oracle object type keeps the name that it was declared
with, such as `INTEGER`, and a column of a table does not. The Oracle type
map now reads `integer`, `int` and `smallint` as a 64 bit integer.

## Firebird calls a function from RDB$DATABASE

A SELECT on Firebird needs a table. The Firebird profile calls a function
that returns a value from `RDB$DATABASE`, which has one row, as the SAP HANA
profile calls it from `DUMMY`.

## What ran

On 2026-12-13, with dbmeta v0.55.8, every example ran on each database that
its `gen.sh` lists:

- booktest ran on all nine databases. On Oracle and SQL Server it called
  `BooksByAuthor`. On Firebird it ran to the end for the first time, and
  called `say_hello`.
- northwind and chinook ran on all nine databases.
- a_bit_of_everything and django ran on their five databases.

## Faults that are not in dbtpl

- The northwind fixture of dbmeta makes the table `hr.staff` on MySQL, which
  refers to `northwind.employees`. A second `dbrun fixture northwind mysql`
  cannot drop `northwind`, so it fails until `hr` is dropped by hand.
- On Firebird, dbmeta gives the default of a column with the word `DEFAULT`,
  such as `DEFAULT ''`. The createdb template writes it after its own
  `DEFAULT`. docs/BACKLOG.md lists both.
