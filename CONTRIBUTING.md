# Contributing to dbtpl

Read three things before you change anything.

[`AGENTS.md`](AGENTS.md) holds the rules: the standing rules, the hard rules,
the Go conventions and the checks to run. It is written for an AI coding
agent, and everything in it applies to a person too. `CLAUDE.md` holds one
line that imports it, for Claude Code.

[`docs/DIALECTS.md`](docs/DIALECTS.md) is every step for adding a database,
in order.

[`docs/decisions`](docs/decisions/README.md) holds every decision this project
made, with the reason. The index lists each decision with its status. Read
the status, because a later decision can amend an earlier one.

Do not decide an open question on your own. Ask a maintainer.

## Before you send a change

Run these commands in the repository root. All of them must pass:

```sh
go build ./...
go vet ./...
go test ./...
go test -tags dbtpl ./templates/...
golangci-lint run ./...
```

If you changed the driver list, write the driver files and the table in
`docs/DATABASES.md` again first:

```sh
go generate ./internal/drivers
```

If you changed the exported API of `loader`, `dialect` or `types`, write the
symbols that custom templates use again:

```sh
./internal/gen.sh
```

## Testing against a server

`go test ./...` needs no server. A test against a server uses `dbrun`, which
the dbmeta repository builds. Set the owner, so that the servers that dbtpl
starts are kept apart from the servers of other projects:

```sh
export DBMETA_OWNER_NAME=dbtpl
dbrun start postgres
```

The examples run against the same servers. `_examples/dbrun.sh` asks dbrun
for the URL of each server, and `_examples/createdb.sh` makes a user and a
database for an example there. To generate, build and run the booktest
example on PostgreSQL, with dbrun on the `PATH`:

```sh
cd _examples/booktest && ./gen.sh -a -d postgres
```

## Agent skills

The repository carries two agent skills. A skill is a set of instructions
that a coding agent loads for a task. `simple-english` sets how prose is
written, and `go-pedantry` sets how Go is written.

`skills-lock.json` names the source of each skill. The `skills` command from
npm writes that file, and version 1.7.0 is the one measured. It writes each
skill into two folders. Codex and the other agents read
`.agents/skills/<name>`, and Claude Code reads `.claude/skills/<name>`.

To install or update a skill, run its command in the repository root:

```sh
npx skills@1.7.0 add AminBlg/SimpleEnglish --skill simple-english --agent codex claude-code --copy -y
npx skills@1.7.0 add oborchers/fractional-cto --skill go-pedantry --agent codex claude-code --copy -y
```

Keep `--copy`. Without it, the command writes `.claude/skills/<name>` as a
symbolic link. A Windows checkout writes a symbolic link as a text file, and
Claude Code then loads no skill and reports nothing. `TestSkillsAreCopies`
fails on a link, and it fails when the two folders differ (D001).

`.claude/settings.local.json` holds the Claude Code permissions of one
person. The root `.gitignore` ignores it.
