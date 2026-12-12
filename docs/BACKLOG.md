# Backlog

Work that is known and not done. Remove an item when it is done, and record
a decision when the work decided something.

## Asked of dbmeta

- dbmeta gives an Oracle function that returns a table, as a pipelined
  function, with the result type `TABLE` and no row for each column. It gives
  an inline table function of SQL Server with no result type and no row for
  each column. dbtpl writes no func for either, as for `books_by_author` in
  the booktest example.
  With a row of the mode `table` for each column, as on PostgreSQL and SAP
  HANA, dbtpl can call it with `SELECT * FROM TABLE(f(args))` (D020).
- dbmeta has no list of the reserved words of a product. dbtpl writes a
  column named for a reserved word with no quotes, as `year` on Firebird, and
  Firebird refuses it, so booktest does not run there (D026). Where the
  database keeps a name in upper case, a quoted name must also be in upper
  case, and the loader gives it in lower case.
