# Backlog

Work that is known and not done. Remove an item when it is done, and record
a decision when the work decided something.

## Asked of dbmeta

dbmeta v0.55.8 gave the columns of a table function on Oracle and SQL
Server, and the reserved words of a product (D029). Two faults are not asked
yet (D029):

- On Firebird, the default of a column starts with the word `DEFAULT`, such
  as `DEFAULT ''`. The createdb template writes `DEFAULT DEFAULT ''`.
- On MySQL, the northwind fixture makes `hr.staff`, which refers to
  `northwind.employees`. A second `dbrun fixture northwind mysql` cannot drop
  `northwind`.

## Go template

- A list read that `slices.Collect` can read (D030). `slices.Collect` takes
  an `iter.Seq[E]`, and a func that reads many rows returns
  `iter.Seq2[*T, error]`. The form that it can read returns a value with an
  iterator of rows and an `Err` method, as `sql.Rows` has. Add it only when a
  user asks for it, and beside the current form, because a caller can forget
  to call `Err`.
