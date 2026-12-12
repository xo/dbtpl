# Backlog

Work that is known and not done. Remove an item when it is done, and record
a decision when the work decided something.

## Asked of dbmeta

- Whether dbmeta trims the trailing space that Oracle writes after a column
  default. dbtpl trims it now.
- The SQLite model reads only the `main` schema. A temporary view lives in
  `temp`, and an attached database in a schema of its own. Query mode works
  around it (D005).
- dbmeta gives a type that Oracle reaches through a public synonym with the
  owner, as `"PUBLIC"."XMLTYPE"`. It leaves out the owner `SYS`, and
  `PUBLIC` owns no types, so it can leave that owner out too. dbtpl drops it
  now.
- dbmeta gives an Oracle vector only as `vector`, so the mapping gives `any`
  (D013). With the number of dimensions and the format, such as `FLOAT32`,
  the mapping can give a slice of the right type.

## Differences after the move

These changed in the output of the booktest example. None of them breaks the
generated code, and each is listed so that a reader of a diff knows why.

- The SQLite schema is named `main`, where it was named for the file.
- SQLite names a foreign key that has no name `fk_<table>_<n>`, from dbmeta.
- MySQL names the primary key index `PRIMARY`, so the methods sort in a
  different order.
- MySQL 8 and later write `INT` for `INT(11)`, and drop `DEFAULT ''` on a
  `TEXT` column. This is the server and not dbtpl.

## Generated code

- A computed SQLite query column with no `CAST` gets the Go type `string`,
  unless it is a call of a function whose result has one type, such as
  `count(*)` (D023). A call inside another call, as `length(max(title))`,
  is not found.
- The upsert on SQL Server and Oracle picks the form of its MERGE by the name
  of the driver, not by the profile (D003). Only SQL Server and Oracle ran
  it. The MERGE of the other databases, such as SAP HANA and Firebird, ends
  in a semicolon, which no example has run.
- A DuckDB macro has no types, so dbtpl writes no func for it (D019).
- A database with no key returned by INSERT leaves the key field zero when
  the table has no other unique columns (D022). Some such databases have a
  function that gives the last key, as SAP HANA has
  `CURRENT_IDENTITY_VALUE()`, which a profile can name.
