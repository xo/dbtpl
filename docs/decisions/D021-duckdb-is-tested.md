# D021. DuckDB is tested

Status: Decided.

The maintainers decided on 2026-12-12 that the profile of DuckDB moves from
`provisional` to `tested`. Hard rule 8 of AGENTS.md lets a profile move only
after the booktest example was generated, built and run against the
database, and a decision records it.

## What ran

On 2026-12-12 the booktest example ran on DuckDB, on the booktest fixture of
dbmeta (D019). The program inserted authors and books, updated a book in a
transaction, upserted a book, read books by an index, followed a foreign
key, searched the tags, which are a `VARCHAR[]`, and deleted a book. All of
it worked.

Two things on DuckDB differ from the other tested databases:

1. A key takes its value from a sequence through its default, as
   `nextval('authors_author_id_seq')`, and the loader treats such a column as
   one that the database fills (D019).
2. An array is `[]any`, which is what the driver reads and writes (D018).

`say_hello` is a macro on DuckDB, with no types. From D025 dbtpl writes a
func for it that takes and returns `any`, and the program calls it.

## What changes

`TestTheTestedTier` checks that the tested tier holds DuckDB with the five
databases that were there before.
