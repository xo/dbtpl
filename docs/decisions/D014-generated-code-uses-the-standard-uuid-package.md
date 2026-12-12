# D014. Generated code uses the standard uuid package

Status: Decided.

The maintainers decided on 2026-12-12 that generated code uses the `uuid`
package of the Go 1.27 standard library in place of `github.com/google/uuid`.
dbtpl also uses `github.com/xo/ox/strcase` in place of
`github.com/kenshaw/snaker` to change the case of a name, and in place of
`github.com/kenshaw/inflector` to make a word singular or plural.

## The uuid package

The default of `--go-uuid` is now `uuid`. A PostgreSQL `uuid` column maps to
`uuid.UUID`, and a nullable one maps to `sql.Null[uuid.UUID]`, because the
standard package has no null type. It mapped to `uuid.NullUUID` before.

The standard `uuid.UUID` is a `[16]byte` with no `Scan` or `Value` method.
pgx 5.13.0 and lib/pq 1.12.3 each read it, write it, and read a NULL into
`sql.Null[uuid.UUID]`. The round trip of the a_bit_of_everything example
(D013) passed on PostgreSQL 19 with the new types.

`--go-uuid=github.com/google/uuid` still works. Its `UUID` has a `Scan`
method, which `sql.Null[uuid.UUID]` calls.

## The strcase package

`strcase` has the functions of snaker under the same names, except that
`DefaultInitialisms` is `Defaults`. Each example was generated again on its
databases, and no name changed.

A custom template reads the packages that `internal/` gives it through
yaegi. That list now has `github.com/xo/ox/strcase` and no longer has
`github.com/kenshaw/snaker`, so a custom template that imports snaker must
import strcase.

## Singular and plural

dbtpl makes a word singular to name a type for a table, and plural to name a
func that returns many rows. From ox v0.9.2, `strcase.Singularize` and
`strcase.Pluralize` do this, and dbtpl no longer uses inflector. The list of
packages for a custom template no longer has inflector.

Each example was generated again on SQLite3, and no name changed. inflector
and strcase give a different word for some names, and strcase gives the
correct one each time. These names change:

- A table named `data` or `metadata` is now the type `Data` or `Metadata`. It
  was `Datum` or `Metadatum`.
- A table named `leaves`, `canvases`, `toes` or `criteria` is now `Leaf`,
  `Canvas`, `Toe` or `Criterion`. inflector gave `Leafe`, `Canvase`, `To` and
  `Criterium`.
- The plural of a type that ends in a digit, such as `Book1`, keeps the
  name. inflector added an s, as in `Book1s`.

`TestSingularize` in `cmd` checks these names.

dbtpl keeps `github.com/kenshaw/glob` for `--include` and `--exclude`, now at
v0.2.0. A pattern matches as it did before. `TestValidType` checks it.
