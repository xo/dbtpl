# D016. modernc is the one SQLite3 driver

Status: Decided.

The maintainers decided on 2026-12-12 that the SQLite3 driver of dbtpl is
`modernc.org/sqlite`, a driver in pure Go. dbtpl no longer links
`github.com/mattn/go-sqlite3`, which needs cgo. This follows D015, which says
that dbtpl links one driver for each database. dbtpl now links 47 drivers.

## Every SQLite3 URL opens modernc

dburl opens a URL with the scheme `sq`, `sqlite` or `sqlite3`, and the path of
a file with the header of SQLite3, through its scheme `sqlite3`. That scheme
names the driver of mattn. `internal/drivers/sqlite.go` registers the scheme
again with the generator of modernc, so each of them opens modernc, which
registers itself as `sqlite`. `TestSqliteOpensModernc` checks each form.

The change is in dbtpl and not in dburl. A program that uses the generated
code and opens the database with dburl uses the scheme `moderncsqlite`, as the
examples do.

## The generated Time type

The generated `Time` type of SQLite3 now writes a time as a string in the
first of `TimestampFormats`, `2006-01-02 15:04:05.999999999-07:00`. It wrote a
`time.Time`, which each driver formats in its own way. mattn writes the same
format, so its users see no change. modernc writes `time.Time.String()` unless
the URL has `_time_format=sqlite`. The `Time` type did not read that format
back from a column whose type modernc does not know as a time. The comment on
`TimestampFormats` said already that the first format is the one written.

The examples no longer add `_loc=auto`, an option of mattn, to a SQLite3 URL.

## What ran

On 2026-12-12 the booktest, northwind, django and a_bit_of_everything
examples ran on SQLite3 through modernc. The round trip of a_bit_of_everything
(D013) read, wrote and read again 60 columns, and 12 in a STRICT table.
