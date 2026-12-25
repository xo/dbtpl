# D036. Cosmos DB gets row types only

Status: Decided.

The maintainers decided on 2026-12-26 that dbtpl does not generate the methods
that write to Azure Cosmos DB. `docs/BACKLOG.md` held that work until dbmeta
read the key of a container.

## Why

dbmeta v0.55.14 gives a container two kinds of column: its `id`, and each path
of its partition key (dbmeta D336). A container declares nothing else about its
documents. All of those columns are in the key, and the driver cannot change a
column of the key. So a type can have an insert and a delete, and no update,
and the insert writes a document without any of its data.

## The functions that read

The function that reads a row by its key is not generated either. It
was generated and run on the emulator on 2026-12-26, and it failed each time:

- The driver binds each parameter by its name, with `sql.Named`.
- Cosmos DB does not know the name `id` on its own. It wants `c.id`.
- The driver takes the container from its DSN, and not from the statement.

A routine gets no function either. Cosmos DB calls a function as `udf.name`,
which the generic profile does not write.

## What changed

- The profile of Cosmos DB sets `TypesOnly`. The Go template then writes the
  type of a row, and no func for it.
- The loader reads a relation of the type `container` as a table. Before this,
  dbtpl skipped every container and wrote no type for it.
- A column with no type becomes `any` in Go. dbmeta gives no type for a path of
  a partition key, because the service declares none.

The path of the URL must name a container, as in `cosmos://.../database/container`,
because Cosmos DB lists its routines and indexes for one container. dbtpl still
writes a type for every container of the database.

`TestTypesOnly`, `TestTableType` and `TestGenericGoType` check these rules.
