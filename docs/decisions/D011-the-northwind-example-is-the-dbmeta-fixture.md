# D011. The northwind example is the dbmeta fixture

Status: Decided.

The maintainers decided on 2026-12-12 that the northwind example generates
code for the full northwind fixture of dbmeta, which `dbrun fixture northwind`
builds. The example had its own copy of a smaller Northwind, taken from the
Yugabyte samples, with one SQL file per database. Those files are gone, and
`_examples/northwind/gen.sh` takes the database and its URL from `dbrun`.

The fixture is Microsoft's Northwind: 13 tables, 16 views and 7 routines on
SQL Server, converted for each product. On 2026-12-12 the example was
generated, built and run against PostgreSQL 19, MySQL 26.10, SQLite3, SQL
Server 2025 and Oracle 26ai.

## What the full database found

A real schema found six faults that the booktest example never reached. All
six are fixed.

1. Two indexes on the same columns gave two functions with one name. The Go
   template now keeps the first, because both look up the same rows.
2. A routine and a view had the same Go name, as the procedure
   `SalesByCategory` and the view `Sales by Category` do. A routine whose Go
   name a table, a view or an enum took now gets the suffix `Proc` or `Func`.
   Its file keeps the name of the routine.
3. PostgreSQL listed the functions of the `citext` extension as routines of
   the schema. A routine that an extension owns is now left out, because
   `CREATE EXTENSION` makes it.
4. Oracle routines that take or return a `SYS_REFCURSOR` named a Go type that
   does not exist. `database/sql` cannot pass a cursor, so the Go code leaves
   such a routine out. The JSON, YAML and CREATE output keep it.
5. Oracle `BINARY_FLOAT` and `BINARY_DOUBLE` had no Go type. They map to
   `float32` and `float64`.
6. An index on an expression had no columns, which broke the CREATE template.
   An index with an expression among its columns is now left out, because no
   field can stand for the expression, and an index on a column and an
   expression is not unique on the column alone.

## The hr schema

The fixture also has a schema named `hr` with what Northwind lacks. It was
generated as a test and is not part of the example. MySQL builds. On the other
servers it found three more faults, which are fixed:

- A foreign key into another schema stopped the run. It is now left out,
  because the generated code holds one schema and has no type for the table
  it names.
- SQL Server `json`, `geography`, `geometry`, `hierarchyid`, `rowversion`,
  `timestamp` and `uniqueidentifier` had no Go type. The first maps to
  `string` and the others to `[]byte`, as the driver scans them.
- SQL Server wrote `nvarchar(max)` as a type named `NvarcharMax`. The loader
  now drops a length of `max`.

What remains in `hr` are the types that a user defines: a composite type on
PostgreSQL, a collection type on Oracle and an alias type on SQL Server.
dbtpl writes a Go type name for each, and the program supplies the type. That
is how dbtpl always treated a custom type, so the example leaves `hr` out.
