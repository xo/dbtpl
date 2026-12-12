# D024. Firebird and SAP HANA upsert with their own statements

Status: Decided.

The maintainers decided on 2026-12-12 that the upsert on Firebird and on SAP
HANA uses the upsert statement of each product, not MERGE.

## Why

The MERGE that dbtpl writes reads the row from `USING (SELECT ? col, ...)`,
with no FROM. Firebird and HANA need a FROM in a SELECT, from `RDB$DATABASE`
and from `DUMMY`. Firebird also cannot learn the type of a parameter in the
list of a SELECT. Each product has a statement of its own, where each
parameter takes the type of its column:

| Mode | Product | Statement |
| --- | --- | --- |
| `update-or-insert` | Firebird | `UPDATE OR INSERT INTO t (...) VALUES (...) MATCHING (key)` |
| `upsert-with-primary-key` | SAP HANA | `UPSERT t (...) VALUES (...) WITH PRIMARY KEY` |

Both bind every column in the order of the table, as the other modes do.

## The end of a MERGE

The MERGE ended in a semicolon on every database but Oracle. SQL Server needs
the semicolon, and a driver of another database can refuse one, as that of
Oracle does. The MERGE now ends in a semicolon only on SQL Server.

## Which code reads the family

The backlog said that the MERGE took its form from the name of the driver.
The value it reads is the family of the profile, as hard rule 2 allows, so
that item was wrong.

## What ran

The northwind example upserts shipper 1 on each of its nine databases, and
reads the new name back.
