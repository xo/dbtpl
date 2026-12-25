# D034. A createdb script runs on Oracle, PostgreSQL and SQL Server

Status: Decided.

The maintainers decided on 2026-12-25 to correct the scripts of these three
databases. Each database refused part of the northwind script.

## The primary key of Oracle

The loader took the first index whose columns are all in the key as the primary
key, because the catalog query did not mark one. A table with an index on one
column of its key then had two primary keys. dbmeta now marks the index that
the constraint uses, so the loader uses that mark, as it does for every other
database. The diagram of the mermaid template was wrong too, and showed one row of
`order_details` for each order.

## The functions of PostgreSQL

The script wrote `LANGUAGE plpgsql` for each function. It now writes the
language that the catalog gives. A function that returns a table gets
`RETURNS TABLE`, and not parameters with `OUT`, which return one row.

The language is a field of `loader.Proc` and of `types.Proc`. The json and yaml
templates do not write it.

## The comments of a view

The loader writes the definition of a view on one line. A comment that starts
with `--` then hid the SQL after it, and the `;` that ends the statement. Such a
comment now becomes one in `/*` and `*/`. The change is in the loader of the
schema, so the comment on the Go type of the view and the json and yaml files
have it too.

## What ran

The northwind script ran whole on each of the three in an empty database. The
booktest script ran whole on PostgreSQL and SQL Server, and did not run on
Oracle. `TestOneLine` checks the comments, and
`TestPostgresFunction` checks the functions.
