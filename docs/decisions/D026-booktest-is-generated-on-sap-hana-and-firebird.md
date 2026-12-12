# D026. Booktest is generated on SAP HANA and Firebird

Status: Decided.

The maintainers decided on 2026-12-12 that the booktest example is generated
on SAP HANA and Firebird, from the booktest fixture of dbmeta v0.55.7 (dbmeta
D324). The program runs on SAP HANA. It does not run on Firebird yet, as the
last section says.

## Query mode on the generic family

No example ran query mode on a database of the generic family before. Two
faults showed:

- The view that query mode makes had a name that started with `_`. Firebird
  takes no such name unless it is quoted. The name now starts with `xo_`.
- SAP HANA made the view in the schema of the user, such as `SYSTEM`, and not
  in the schema of `-s`. dbmeta does not read `SYSTEM`, so the view had no
  columns. Where the profile qualifies names and makes no temporary view, the
  view is now made in the schema of `-s`.

## Firebird has no schemas

The booktest fixture shares one Firebird database with the northwind fixture.
The booktest `gen.sh` reads only `authors`, `books`, `say_hello` and
`books_by_author` with `-i`, and the northwind `gen.sh` leaves them out with
`-e`.

## A table function whose columns are not known

dbmeta gives the result of `books_by_author` on Oracle as `TABLE`, and on SQL
Server with no result type. It gives no row for each column on either. The
loader now writes no func for a function that returns `TABLE` or that has no
result type, because it has no Go type to return. A function that returns
nothing has the result type `void`. dbmeta v0.55.8 gives the columns on
both, and D029 writes a func for each.

## The key of an author on SAP HANA

SAP HANA returns no key from an INSERT, and `authors` has no unique column
other than its key, so `Insert` leaves the key zero (D022). The program reads
the author back by its name, as D022 tells a caller to do.

## The tiers

SAP HANA and Firebird stay `provisional`. Hard rule 8 lets a maintainer move
each to `tested` with a decision of its own, now that booktest ran on it.

## What ran

On 2026-12-12, with dbmeta v0.55.7:

- booktest ran on all nine databases but Firebird. On SAP HANA 2.00.088 it
  inserted, updated, upserted, read and deleted the rows, ran the query, and
  called `say_hello`.
- northwind ran on all nine databases, Firebird and SAP HANA among them.
- a_bit_of_everything and django ran on their five databases.

## Firebird and the word YEAR

The column `year` is `"YEAR"` on Firebird, because `YEAR` is a reserved word.
The generated SQL writes `year` with no quotes, and Firebird refuses it. dbtpl
quotes a name only when the database folds it to another case or it is not a
plain word. It has no list of reserved words, and hard rule 1 keeps such a
fact in dbmeta. dbmeta was asked for one. A quoted name must also be in the
case that Firebird keeps, `"YEAR"`, and the loader gives it in lower case.
docs/BACKLOG.md lists both. The maintainer chose to wait for dbmeta. dbtpl
keeps no list of reserved words of its own. dbmeta v0.55.8 gives the fact,
and D029 quotes the name.
