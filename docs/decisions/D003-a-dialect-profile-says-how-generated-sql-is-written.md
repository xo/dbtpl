# D003. A dialect profile says how generated SQL is written

Status: Decided.

The maintainers decided on 2026-12-12 that the knowledge of how to write SQL
for a database lives in the `dialect` package, as one profile per dialect.
[DIALECTS.md](../DIALECTS.md) describes the fields.

## Why a profile and not the driver name

The templates tested the name of the driver: `postgres`, `mysql`, `sqlite3`,
`sqlserver` and `oracle`. A sixth database needed a branch in every template.
With about fifty databases that does not scale, and most of them write an
INSERT one of six ways and an upsert one of three. A template now asks
`insert "returning"` or `upsert`, and a new database is a row in a table.

## The template functions

`driver` still matches the name of the dialect, so a custom template that
tested `driver "postgres"` works as before. `family` matches the family, and
`insert` and `upsert` match the modes. The built in templates use `family`,
`insert` and `upsert`.

## The tiers

Each profile has a tier. `tested` means the booktest example was generated,
built and run against the database. `provisional` means nobody ran the
generated code. A database moves up when it is run, and a decision records
it. The flagship models that were asked about the overhaul all asked for a
tier, so that a user can tell a working database from a listed one.
