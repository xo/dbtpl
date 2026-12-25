# Backlog

Work that is known and not done. Remove an item when it is done, and record
a decision when the work decided something.

## Asked of dbmeta

One fact is asked, and no release of dbmeta gives it yet:

- On Azure Cosmos DB, dbmeta gives a container no column and no key (dbmeta
  D233). So the Go template writes no Insert, Update, Delete or Save for it,
  although the driver can write from dbimp v0.27.2 (dbimp D242). dbtpl asked
  for the columns, and for a key of `id` and the partition key. dbimp v0.29.0
  gives their paths with `"$document_key_paths"` (dbimp D244). The key must
  hold both, because an UPDATE of the driver cannot SET either one, and its
  WHERE takes only those two columns. The generic profile already writes SQL
  that the driver reads: a qualified name, quoted names and `@p1`
  placeholders.

When dbmeta gives the columns and the key of a Cosmos DB container, these
limits of the driver decide what the Go template can write (dbimp D242):

- The driver reads the partition key from a statement only when the key has
  one path of one name, such as `/pk`. Write the funcs for such a container
  only.
- A nested path, such as `/address/city`, needs the option `WithPartitionKey`
  of the driver, which a generated func does not set. A column named
  `address/city` writes an attribute with that name and not the nested value,
  and gives no error.
- The driver does not support a partition key with more than one path.
- A container with its partition key on `/id` has a key of one column. UPDATE
  and DELETE by `id` alone need dbimp v0.29.0 or later.

## createdb template

- On DuckDB, Firebird and SAP HANA, a column that the database numbers has no
  type. The script holds `author_id ,` and the database refuses it.
  `resolveSequence` in `templates/createdb/createdb.go` returns an empty
  string for a driver that it does not name. Write the form of each database,
  and run the script of the booktest example on each one.

## Go template

- A list read that `slices.Collect` can read (D030). `slices.Collect` takes
  an `iter.Seq[E]`, and a func that reads many rows returns
  `iter.Seq2[*T, error]`. The form that it can read returns a value with an
  iterator of rows and an `Err` method, as `sql.Rows` has. Add it only when a
  user asks for it, and beside the current form, because a caller can forget
  to call `Err`.
