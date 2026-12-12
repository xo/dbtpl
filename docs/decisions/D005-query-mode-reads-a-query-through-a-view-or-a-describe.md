# D005. Query mode reads a query through a view or a describe

Status: Decided.

The maintainers decided on 2026-12-12 how query mode learns the columns of a
query, now that dbtpl holds no catalog query (D002).

## With a view

When the profile has `View`, query mode makes a view of the query, reads the
columns of the view through dbmeta, and drops the view. A view gives the
declared type and whether a column can be NULL, which the database knows
better than the driver. `TempView` makes the view temporary where the
database can, so that it never outlives the connection. Oracle makes a
global temporary table in place of a view, as dbtpl did before.

The view is made, read and dropped on one connection, through
`loader.WithConn`. A pool can hand two statements two connections, and a
temporary view is visible only on the connection that made it.

## Without a view

When the profile has no `View`, query mode runs the query with a `WHERE 1 = 0`
and reads the column types that the driver reports, through
`loader.DescribeQuery`. The driver knows less than the catalog, so every
column is read as one that can be NULL unless the driver says otherwise.

SQLite takes this path. dbmeta reads only the `main` schema of SQLite, and a
temporary view lives in `temp`, so the view gave no columns. The output for
the booktest example is the same as it was before the move.

From v0.55.7, dbmeta reads the `temp` schema of SQLite when it is asked for
it. SQLite still takes this path, because a view gives no more. SQLite says
that each column of a view can be NULL, even a column of a `NOT NULL` column
of a table. It gives no type for an expression, other than a `CAST`. The
table that `sqliteTypes` makes from the query gives the same types.

## Why not ask dbmeta

The models that were asked about the overhaul agreed that the shape of a
query result is not metadata of the database, and that dbmeta stays a reader
of the catalog. dbtpl owns the view because dbtpl owns the query.
