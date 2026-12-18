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

One fact is not asked yet:

- On Azure Cosmos DB, dbmeta gives a container no column and no key (dbmeta
  D233). So the Go template writes no Insert, Update, Delete or Save for it,
  although the driver can write from dbimp v0.27.2 (dbimp D242). Ask dbmeta
  for the columns, and for a key of `id` and the partition key. The key must
  hold both, because an UPDATE of the driver cannot SET either one, and its
  WHERE takes only those two columns. The generic profile already writes SQL
  that the driver reads: a qualified name, quoted names and `@p1`
  placeholders.

## Go template

- A list read that `slices.Collect` can read (D030). `slices.Collect` takes
  an `iter.Seq[E]`, and a func that reads many rows returns
  `iter.Seq2[*T, error]`. The form that it can read returns a value with an
  iterator of rows and an `Err` method, as `sql.Rows` has. Add it only when a
  user asks for it, and beside the current form, because a caller can forget
  to call `Err`.
