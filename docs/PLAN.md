# Plan

## Purpose

dbtpl reads the schema of a database, or the result of a query, and writes Go
code and other files from templates. It ships templates for Go, for a JSON
and a YAML dump of the schema, for a Graphviz and a Mermaid diagram, and
for a CREATE script. A user can write templates of their own.

## Architecture

| Package | What it holds |
| --- | --- |
| `cmd` | The command line: the `schema`, `query` and `dump` commands. |
| `loader` | The read of a schema through dbmeta, query mode, and the Go type mappings. |
| `dialect` | One profile per dialect: how the generated SQL is written (D003). |
| `internal/drivers` | One file per driver, generated from a list (D004). |
| `templates` | The built in templates and the functions they call. |
| `types` | The types a template reads: `Schema`, `Table`, `Field` and the rest. |
| `internal` | The symbols that let a custom template run Go code through yaegi. |

A run goes like this:

1. `cmd` parses the URL with dburl and opens the database with the driver that
   dburl names.
2. `loader.Open` opens dbmeta for the dialect and puts both on the context.
3. `cmd` reads the schema through the loader into `types.Schema`.
4. The templates run against the schema and the profile of the dialect, and
   write the files.

## What exists

- Every metadata read goes through dbmeta (D002).
- 47 drivers, the set that `usql` links and dbmeta reads, with one driver for
  each database (D004, D015, D016).
- PostgreSQL, MySQL, SQLite3, SQL Server and Oracle were generated, built and
  run with the booktest example after the move (D010). DuckDB was run by
  hand.

## Testing

`go test ./...` needs no database. It checks the documents, the skills, the
dialect profiles, the type mappings, and a full generation against SQLite in
memory, with the pure Go driver.

A test against a server uses `dbrun` from the dbmeta repository, which starts
each server in a container. Set `DBMETA_OWNER_NAME=dbtpl` so that the servers
that dbtpl starts are its own.

## Open questions

- Which databases move to `tested` next. Each needs the booktest example and
  a server that `dbrun` can start.
- Whether the `--postgres-oids` flag comes back. dbmeta gives no
  OID, and no user asked for them.
