# D030. A func that reads many rows returns an iterator

Status: Decided. Amends D020.

The maintainers decided on 2026-12-14 that a func of the Go template that can
read many rows returns `iter.Seq2[*T, error]`, and no longer `[]*T`. The
template writes one generic func for the loop that each such func repeated
before. This amends D020: a function that returns a table now returns an
iterator over its rows.

## What changed

These funcs return `iter.Seq2[*T, error]`:

- A func of an index that is not unique, such as `BooksByTitleYear`.
- A func of a function that returns a table, such as `SalesByYear`.
- A func of query mode without `-1`, such as `AuthorBookResultsByTags`.

A view gets a func that reads all its rows. Its name is `All` and the name of
the view, such as `AllProductsByCategory`. Before, a view got a struct and no
func.

Nothing else changed. A func of a unique index, and a query with `-1`, return
`(*T, error)`, and `sql.ErrNoRows` when there is no row. The row types, the
nullable types, the foreign key methods, `Save`, `Exists` and `Deleted` are
the same.

## The shared funcs

The file `dbtpl.dbtpl.go` has three new funcs:

- `queryRows` returns the iterator. It runs the query when a loop starts. It
  closes the rows when the loop ends, breaks, returns or panics. An error is
  yielded once, with a nil row, and ends the loop.
- `queryRow` reads one row.
- `Collect` reads all the rows of an iterator into a slice, and returns a nil
  slice and the error when a row fails.

A table that has an index, and a view, get a func such as `scanBook`, which
reads one row. Every read of the table uses it. A function that returns a
table, and a query, scan their rows in the func itself. In the context mode
`disable`, `queryRows` and `queryRow` take no context, as the `DB` interface
of that mode has no `QueryContext`.

## Why

1. A caller can read rows one at a time, and stop with `break` before the
   last row.
2. One func per query is enough, because `Collect` gives the slice.
3. The loop, with `rows.Close` and `rows.Err`, is in one place, and one test
   covers it.

A row stays a pointer. `Insert` stores the key that the database made, and
`Insert` and `Delete` set the state of the row. Every part of a program that
holds the same pointer sees that.

## The cost: the connection

An iterator holds its connection until the loop ends. A second query inside
the loop needs a second connection. On a pool of one connection it blocks. On
a `*sql.Tx` the result depends on the driver. The foreign key methods make
such a query easy to write. So each iterator func says, in its comment, to
read the rows with `Collect` first. The README says the same, with an
example. The booktest example uses `Collect` where it follows a foreign key,
and a loop where it only prints.

## Migration

A call of a func that returned `[]*T` no longer builds. Wrap it in `Collect`:

```go
books, err := models.Collect(models.BooksByTitleYear(ctx, db, "a title", 2016))
```

That keeps the old behavior: the rows are read and the connection is free
before the next line runs.

## What was not done

`slices.Collect` cannot read these iterators, because it takes an
`iter.Seq[E]`. A form that it can read returns a value with an iterator of
rows and an `Err` method, as `sql.Rows` has. It is not the default, because a
caller can forget to call `Err`. docs/BACKLOG.md lists it.

`sql.Null[T]` for nullable columns, a generic value for each table, and a
foreign key method named for its column were each left for a later change.

## What ran

`TestGenerateSQLite` generates the code for a schema with a view, and tests it
against SQLite with one connection. A loop reads every row. A break releases
the connection. `Collect` and a foreign key query for each row do not block.
A query that fails yields one error. The test fails, at the deadline, when
`queryRows` does not close its rows.

On 2026-12-14 every example was generated again on each database that its
`gen.sh` lists, and its program built and ran:

- booktest, northwind and chinook ran on all nine databases.
- a_bit_of_everything and django ran on their five databases.

A second run of a_bit_of_everything without `-a` fails, because the rows of
the first run are still in the table. With `-a`, it applies its fixture
again, and it passes.
