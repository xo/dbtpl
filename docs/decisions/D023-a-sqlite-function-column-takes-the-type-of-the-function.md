# D023. A SQLite function column takes the type of the function

Status: Decided.

The maintainers decided on 2026-12-12 that in query mode on SQLite, a
column that is a call of a function whose result has one type takes that
type. Before, such a column had the Go type `string`.

## Why

A SQLite driver gives no type for a column that is an expression. Query mode
reads the type of the same column in a table made from the query (D005), but
SQLite gives no type there either to a call with no `CAST`, such as
`count(*)`. dbtpl cannot read the type, so it gives the type that the
function always returns.

## The functions

`count`, `length`, `octet_length`, `instr`, `unicode`, `changes`,
`total_changes`, `last_insert_rowid` and `random` give an integer. `avg` and
`total` give a real. A function such as `sum`, `min` or `max` has the type of
its argument, so it is not in the list. SQLite does not give the type of the
argument either, so its column is still `string`. To type such a column,
write a `CAST`, which SQLite gives a type in a table made from the query.

## How dbtpl finds the function

A column with no AS has the text of its expression as its name, such as
`count(*)`. For a column with AS, `sqliteFuncType` in `loader/view.go`
finds the call and its name in the text of the query. It reads the outer
call of a call inside another call, so `length(max(title))` is an integer.

## Tests

`TestSqliteFuncType` checks the list and the search of the query.
`TestGenerateSQLite` generates a query with `count(*)`, `avg(year) AS mean`
and `length(max(title)) longest`, and checks that the fields are `int`,
`float64` and `int`.
