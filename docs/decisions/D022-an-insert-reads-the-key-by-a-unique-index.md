# D022. An insert reads the key again by a unique index

Status: Decided.

The maintainers decided on 2026-12-12 that on a database whose INSERT
returns no key, the generated insert reads the key again by the columns of a
unique index. Before, the key field stayed zero.

## Where it applies

It applies to the profiles whose insert mode is `InsertNone`, such as SAP
HANA, Redshift, Vertica, Exasol, Snowflake, BigQuery and Databricks. Each
other mode reads the key from the insert, and does not change.

The insert reads the key by the first unique index of the table that is not
its primary key, and whose columns the insert writes and cannot be NULL. A
column that the database fills itself does not count, and neither does a
column that can be NULL, because a NULL matches no row. Where a table has no
such index, the key field stays zero, as before. docs/BACKLOG.md lists that
case.

## A function that gives the last key

Some of these databases have a function that gives the last key that the
session made, as SAP HANA has `CURRENT_IDENTITY_VALUE()`. dbtpl does not use
one. The generated code takes a `DB`, which is often a `*sql.DB`, a pool of
connections. The SELECT of the function can run on a connection other than
that of the INSERT, and then it gives the key of another row, with no error.
A key read by a unique index is right on any connection.

## The generated code

After the INSERT, the code runs a SELECT of the key, with the unique columns
in the WHERE clause, and scans the key into the field:

```go
const keystr = `SELECT item_id FROM main.items WHERE code = ?`
logf(keystr, i.Code)
if err := db.QueryRowContext(ctx, keystr, i.Code).Scan(&i.ItemID); err != nil {
	return logerror(err)
}
```

The template reads the columns from a new field of its `Table`, `Unique`.

## A fault in yaegi

The templates run in yaegi, and yaegi got an assignment to two variables
wrong a second time: `call, params = "db.QueryRowContext", ...` kept the old
value of `call`. D018 records the first time. The func that writes this code
now assigns one variable at a time.

## What ran

No tested database uses `InsertNone`, and no example inserts on one. On
2026-12-12 a dbtpl built with the profile of DuckDB set to `InsertNone`
generated code for a table with a sequence key and a unique column. Two
inserts read the keys 1 and 2. A table with no other unique column kept the
comment that says the key is not set.
