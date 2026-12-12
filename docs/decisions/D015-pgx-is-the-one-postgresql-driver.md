# D015. pgx is the one PostgreSQL driver

Status: Decided.

The maintainers decided on 2026-12-12 that dbtpl links one driver for each
database, and that the PostgreSQL driver is pgx. dbtpl does not need a second
driver for the same database, as `usql` has. This changes D004: dbtpl no
longer links lib/pq, and links 48 drivers.

## Generated code

Generated code for PostgreSQL no longer uses lib/pq.

- An array is a Go slice, such as `[]int`, `[]string`, `[]time.Time` or
  `[]uuid.UUID`. An array of any other type, such as an enum or `inet`, is
  `[]string`. A NULL array is a nil slice. It was a type of lib/pq, such as
  `pq.Int64Array`.
- The flag `--go-array-mode`, which chose between the types of lib/pq and Go
  slices, is gone.
- An `hstore` is `string`. It was `hstore.Hstore` of lib/pq. pgx does not
  know the type, which an extension adds, so it reads and writes the text.

pgx 5.13.0 scans a column into the destination itself, through the
`driver.RowsColumnScanner` of Go 1.26. On PostgreSQL 19, a Go slice read,
wrote and took NULL for arrays of `int2`, `int4`, `int8`, `float4`,
`float8`, `bool`, `text`, `bytea`, `date`, `timestamptz`, `uuid`, `inet` and
an enum. The booktest, northwind and a_bit_of_everything examples ran again
on PostgreSQL 19.

## The loader

`PostgresGoType` is now a `GoTypeFunc` and maps an array itself. The
functions `PQPostgresGoType` and `StdlibPostgresGoType` are gone, and
`GoTypeFor` no longer takes an array mode. A custom template that called them
must call `PostgresGoType` or `GoTypeFor(ctx)`.
