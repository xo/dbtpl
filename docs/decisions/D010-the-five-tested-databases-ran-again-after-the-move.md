# D010. The five tested databases ran again after the move

Status: Decided.

On 2026-12-12 the booktest example was generated, built and run against all
five databases of the `tested` tier (D003), each started by `dbrun` or
embedded, with dbmeta v0.55.0:

| Database | Release | Result |
| --- | --- | --- |
| PostgreSQL | 19 | passes, with the stored function |
| MySQL | 26.10 | passes, with the stored procedure |
| SQLite3 | the linked library | passes |
| SQL Server | 2025 | passes, with the stored procedure |
| Oracle | 26ai | passes, with the stored function |

The maintainers decided that the five keep the `tested` tier.

## What the runs found

The runs found five faults in the move to dbmeta. All five are fixed.

1. SQL Server writes the at sign of a parameter as part of its name, as in
   `@name`, and the generator failed on it. The loader now drops the at sign.
2. Oracle reads `INTEGER` as `NUMBER(*,0)`, and the type mapping did not
   read the `*`, so the generated code named a type that did not exist. The
   loader now writes the `*` as 0.
3. Query mode made the Oracle temporary table with a name in mixed case, and
   Oracle keeps an unquoted name in upper case, so the result type had no
   fields. The name is now in upper case.
4. The `oracle` driver type, which is the default since dbtpl moved to
   `github.com/xo/oracle`, had no INSERT statement. It binds an output
   parameter as go-ora does, so it now writes the same statement.
5. Oracle keeps the body of a routine as lines in `ALL_SOURCE`, which dbmeta
   gives as the Source kind and not as a field of the function. The loader
   now joins those lines, so the CREATE script holds the routine again.

A sixth difference is not a fault. Oracle writes a column default with a
trailing space. From dbmeta v0.55.7, dbmeta trims it (dbmeta D321). The Oracle CREATE script now holds the defaults of its columns,
which the old query left out.

## What changed in the output

The Go code of SQL Server and Oracle is the same as before, apart from one doc
comment. The JSON and YAML dumps now give the declared precision of a type,
such as `datetime2(7)` for SQL Server, where the old query gave the internal
one. The serial columns of PostgreSQL are found through
`Column.OwnedSequence`, which dbmeta v0.55.0 added, and the output did not
change.

These also changed in the output of the booktest example. None of them
breaks the generated code:

- The SQLite schema is named `main`, where it was named for the file.
- SQLite names a foreign key that has no name `fk_<table>_<n>`, from dbmeta.
- MySQL names the index of the primary key `PRIMARY`, so the methods sort in
  a different order.
- MySQL 8 and later write `INT` for `INT(11)`, and drop `DEFAULT ''` on a
  `TEXT` column. This is the server and not dbtpl.
