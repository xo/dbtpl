# D020. A function that returns a table returns its rows

Status: Amended by D030.

The maintainers decided on 2026-12-12 that the code that dbtpl generates for
a function that returns a table returns all of its rows. Before, it read one
row, and it called the function in the form of a function that returns a
value. That form failed on SAP HANA, so the northwind example left out the
seven table functions of HANA.

## Which function returns a table

dbmeta gives a row with the mode `table` for each column of the table that a
function returns. From dbmeta v0.55.6, a table function of SAP HANA has no
other return row (dbmeta D319). The loader marks such a row with `IsTable`,
and the template reads it as `Proc.Table`. The JSON and YAML outputs write
`"table": true` for the function.

## The form of the call

A profile has a new field, `TableFunc`, which is the form of a call to a
function that returns a table. It has the same two verbs as `Func`:

| Profile | `TableFunc` |
| --- | --- |
| PostgreSQL family, SQL Server, and every database of the generic family | `SELECT * FROM %s(%s)` |
| Oracle | `SELECT * FROM TABLE(%s(%s))` |
| MySQL family, SQLite | empty |

MySQL and SQLite have no function that returns a table. Where `TableFunc` is
empty, the code reads one row, as before. `TestTableFunc` checks the forms.

On SAP HANA, a function that returns a value is called from the table
`DUMMY`, so its `Func` is `SELECT %s(%s) FROM DUMMY`.

## The generated code

For a function that returns a table, the template writes a struct named for
the function with `Result` at the end, with a field for each column. The
function returns a slice of pointers to that struct. For example:

```go
type TenMostExpensiveProductsResult struct {
	TenMostExpensiveProducts string
	UnitPrice                string
}

func TenMostExpensiveProducts(ctx context.Context, db DB) ([]*TenMostExpensiveProductsResult, error)
```

This changes the signature of each such function on PostgreSQL. Code that
called one of them must read the slice.

## What ran

On 2026-12-12 the northwind example called `ten_most_expensive_products` and
read 10 rows on PostgreSQL 19 and on SAP HANA 2.00.088. Northwind on HANA now
has all seven table functions. The SQL Server and Oracle forms did not run,
because no example has a function that returns a table on them.
