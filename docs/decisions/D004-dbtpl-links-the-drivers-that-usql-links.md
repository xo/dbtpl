# D004. dbtpl links the drivers that usql links

Status: Decided.

The maintainers decided on 2026-12-12 that dbtpl supports every database that
has a dbmeta model and a driver in `usql`. That is 47 drivers.
[DATABASES.md](../DATABASES.md) lists them.

D015 changed this: PostgreSQL has one driver, pgx, where `usql` also links
lib/pq. Before D015, dbtpl linked lib/pq as well. D016 changed it again:
SQLite3 has one driver, modernc.org/sqlite, where `usql` also links
github.com/mattn/go-sqlite3.

## One file per driver

`internal/drivers/gen.go` holds the list. `go generate ./internal/drivers`
writes one file per driver, which imports the driver and its dbmeta model,
and writes the table in DATABASES.md. Each file has a build constraint like
the one in `usql`:

    //go:build (!no_drivers || pgx) && !no_pgx

A build can leave a driver out with `-tags no_<scheme>`, or link only the
drivers it names with `-tags 'no_drivers <scheme> ...'`.

## The opt-in drivers

SAP HANA and YDB are linked only when a build names their tag, because
`usql` treats them the same way. Their drivers are large, and the HANA
driver needs a newer toolchain than the rest.

## Where the driver name comes from

The driver that `sql.Open` takes comes from dburl, as `URL.Driver`, and the
dialect from `URL.Dialect`. dbtpl names no driver itself, so dburl stays the
one place that maps a scheme to a driver.
