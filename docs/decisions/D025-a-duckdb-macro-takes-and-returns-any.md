# D025. A DuckDB macro takes and returns any value

Status: Decided.

The maintainers decided on 2026-12-12 that dbtpl generates a func for a
scalar macro of DuckDB. Before, it wrote no func, because a macro has no
types (D019).

## The types

dbmeta gives a macro with the kind `macro`, the names of its parameters, and
no types. The loader reads such a macro as a function. Its result and each
parameter with no type are of the type `ANY` of DuckDB, which maps to the Go
type `any`. For example:

```go
func SayHello(ctx context.Context, db DB, name any) (any, error)
```

The driver gives the result in the Go type of the value, such as `string`.
A table macro of DuckDB has another kind, and dbtpl still writes no func for
it.

## The CREATE script

dbmeta gives the body of a macro, with no signature. The loader writes the
whole statement, as `CREATE MACRO say_hello(name) AS ('hello ' || "name")`,
so the createdb template writes a script that makes the macro again.
`TestMacroDef` checks it.

## What ran

On 2026-12-12 the booktest example called `say_hello` on DuckDB and read
`hello john`. The CREATE script of the example made the macro on an empty
database, and the macro ran.
