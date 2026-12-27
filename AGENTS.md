# dbtpl

`dbtpl` reads the schema of a database, or the result of a query, and writes
Go code and other files from templates. It reads every fact about a schema
through [dbmeta][dbmeta], and reaches every database that dbmeta reads and
[usql][usql] links.

## Standing rules

These rules hold in every `xo` repository, for every coding agent (D001).

1. Stage changes for review. Commit and push only when a maintainer says so.
   Rebase on `main`, and never make a merge commit.
2. Load the `simple-english` skill before you write any text that a person
   reads: a document, a code comment, an error message or a commit message.
   Follow it for that text.
3. Load the `go-pedantry` skill before you write or review Go code. Follow it
   where it does not conflict with a rule in this file. A rule here wins.
4. Never put a `Claude-Session:` line, or any other claude.ai session link or ID,
   in a commit message, a pull request, an issue, a release note or a comment.

`CLAUDE.md` holds one line that imports this file, so that Claude Code and
every other agent read the same rules. Edit this file, not that one.

## Which document to read

| If you are | Read |
| --- | --- |
| adding a database or changing how its SQL is written | [docs/DIALECTS.md](docs/DIALECTS.md), every step of Adding a dialect |
| looking for the databases and their drivers | [docs/DATABASES.md](docs/DATABASES.md) |
| changing the loader, query mode or the architecture | [docs/PLAN.md](docs/PLAN.md) |
| asking why something is the way it is | [docs/decisions/README.md](docs/decisions/README.md) |
| looking for work that is known and not done | [docs/BACKLOG.md](docs/BACKLOG.md) |
| installing or updating an agent skill | [CONTRIBUTING.md](CONTRIBUTING.md) |
| looking for what dbtpl does and its flags | [README.md](README.md) |

A document that is not in that table does not exist. If you cannot find where
something is written down, it is not written down. Ask. Do not decide it
yourself and do not write it as though it were settled.

## Hard rules

1. dbtpl holds no query against a catalog. A fact about a schema comes from
   dbmeta. When dbmeta does not give a fact, ask the dbmeta project for it,
   list it in [docs/BACKLOG.md](docs/BACKLOG.md), and do not query it here
   (D002).
2. A template never tests the name of a database to choose its SQL. It asks
   the profile, through `family`, `insert` and `upsert`. A new database is a
   row in `dialect/dialect.go` (D003).
3. Do not borrow the statement of another product for a profile. When a
   product has no upsert or cannot return a key, leave the mode empty.
4. The driver list lives in `internal/drivers/gen.go`. Change the list and run
   `go generate ./internal/drivers`. Do not edit a generated driver file or
   the table in `docs/DATABASES.md` by hand (D004).
5. The row types of the loader keep the field names of the old `models`
   types, because custom templates read them. Do not rename a field.
6. A database server for a test is started with `dbrun` from the dbmeta
   repository, with `DBMETA_OWNER_NAME=dbtpl`. Do not run a container by
   hand.
7. When a rule can be tested, write the test in the same change.
8. A profile moves to `tested` only after the booktest example was generated,
   built and run against the database, and a decision records it.

## Layout

| Path | What it holds |
| --- | --- |
| `main.go` | The entry point, which links the drivers. |
| `cmd/` | The command line. |
| `loader/` | The read through dbmeta, query mode and the Go type mappings. |
| `dialect/` | One profile per dialect. |
| `internal/drivers/` | One generated file per driver. |
| `internal/sqlite/` | Gives every SQLite3 URL to modernc.org/sqlite, for dbtpl and the examples. |
| `internal/` | The yaegi symbols for custom templates, written by `internal/gen.sh`. |
| `templates/` | The built in templates. |
| `types/` | The types a template reads. |
| `_examples/` | The examples, each generated against several databases. |

## Go conventions

Match the surrounding code. Errors are constants of a string type named
`Error`, as `loader.ErrNoModel` is, or wrapped with `fmt.Errorf("...: %w")`.
An error string starts with a lowercase letter. A receiver is one or two
letters.

The exported API of `loader` and `dialect` is read by custom templates
through yaegi. When it changes, run `internal/gen.sh` to write the symbols
again.

## Before you stage

First run `go run gen.go`. It writes the list of databases in `README.md`
from the driver list and the profiles. `go generate .` runs it after the
driver files. `TestReadmeIsGenerated` fails when the list is out of date.

All six must pass:

```sh
go build ./...
go vet ./...
go vet -tags dbtpl ./templates/...
go test ./...
go test -tags dbtpl ./templates/...
golangci-lint run ./...
```

The built in templates build only with the tag `dbtpl`, because yaegi runs
them. The second `go vet`, the second `go test` and the configuration of
golangci-lint read them with that tag.

When a template changed, generate the booktest example again for SQLite, then
build and run it. `-a` applies the schema and `-b` builds the result:

```sh
cd _examples/booktest && ./gen.sh -a -b -d sqlite3
```

## Writing documentation

Standing rule 2 applies. `TestProseIsSimpleEnglish` checks the rules that a
machine can check, over the files that D007 lists.

[dbmeta]: https://github.com/xo/dbmeta
[usql]: https://github.com/xo/usql
