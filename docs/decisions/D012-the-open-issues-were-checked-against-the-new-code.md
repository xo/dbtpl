# D012. The open issues were checked against the new code

Status: Decided.

On 2026-12-12 the maintainers decided to check every open issue and pull
request on GitHub against the code before issues and pull requests were turned
off. Questions and reports now go to GitHub Discussions. GPT-6 Astra and
Gemini 3.1 Pro each judged all 72 items. Each item that the code can still
have was then run against PostgreSQL 19, MySQL 26.10, SQLite3, SQL Server 2025
or Oracle 26ai.

## Fixed here

| Issue or PR | What was wrong |
| --- | --- |
| #439 | A foreign key whose columns are in another order than the key it refers to called a func that does not exist. The call now follows the order of the unique index that it refers to, and it uses that index's func. |
| #433, #434 | The columns 1x, 2x and 3x all gave the field X. A name now moves its first digits to its end, so they give X1, X2 and X3. The SQL quotes such a column. |
| #441, #408 | A table named MyTable on PostgreSQL was written without quotes, so PostgreSQL read mytable. A name is now quoted when its characters need it, or when the product folds it to another case (`loader.NeedsQuote`). |
| #415 | An insert read the key that the database made into the first column of the primary key. It now reads it into the column that the database fills. |
| #421 | The func of a nullable foreign key converted a `uuid.NullUUID` to a `uuid.UUID`. It now reads the value of the null type, and gives `sql.ErrNoRows` when the key is null. |
| #424, #394 | A query with `TOP (%%n int%%)` or `LIMIT %%n int%%` failed, because the query was described with NULL for each parameter. A number parameter is now 0. |
| #361 | A SQL Server routine with a parameter named `@type` passed the Go keyword `type` to `sql.Named`. It now passes the Go name. |
| #380 | `integer[]` and `smallint[]` gave `pq.GenericArray`. They now give `pq.Int64Array` and `pq.Int32Array`, or `[]int` and `[]int16` with `--go-array-mode stdlib`. |
| #359 | A PostgreSQL range gave a type that does not exist. A range is now a string. |
| #414 | The array mode flag was never read. It is now read, and its default is `pq`, which is what ran before. |
| #416, #417 | The Oracle MERGE had no space before its alias. |
| #438 | The README told how to install a package that the AUR never had. |
| #327 | The custom template example in the README did not run. The new example was run against SQLite. |
| #435, #436, #407, #423, #320, #345 | Fixed earlier, as D011 records. |

The full Northwind fixture of dbmeta also found that a SQL Server procedure
named with a space, `Sales by Year`, was called without quotes. The quoting
rule fixes it.

## Fixed by dbmeta

No catalog query is in dbtpl now (D002), and these all ran correctly:

- #429, #430 and #344: enum labels are in their order, also after `ALTER TYPE
  ... ADD VALUE ... BEFORE`, which gives a fractional sort order.
- #339: each enum is read once.
- #413 and #368: a schema other than public, with its routines.
- #405: a partitioned table. Each partition is also a table of its own.
- #431, #432 and #370: a routine with no text.
- #384, #346, #347: a trigger function is left out, `note_archives` gives
  `NoteArchive`, and a SQLite `INTEGER PRIMARY KEY` is the key the database
  makes.
- #425 and #437: the build and CI are current.

dbmeta v0.55.1 fixed one fault that this work found: it gave rowid to the first
column of a SQLite primary key of several columns.

## Checked again

- #419 was ORA-01489 in a catalog query on Oracle 19c. The query is in dbmeta
  now. dbtpl read the Northwind fixture on Oracle 19c with no error, and wrote
  the same Go files as on Oracle 26ai.
- #386 and #387 were Windows errors when the templates loaded. The code fixed
  both in 2023: the file system of the templates turns a Windows path into a
  path with forward slashes (c57bd10), and the symbols include `os/exec`
  (8ff53af). They were checked by reading the code, not on Windows.

## Found while checking

On SQL Server, an insert that failed reported a NULL key in place of its error,
such as a NOT NULL or UNIQUE violation. SQL Server runs the rest of the batch
after the INSERT fails, so `SELECT SCOPE_IDENTITY()` gives NULL, and the driver
gives the error of the INSERT after that row. The insert now reads the key as
a `sql.NullInt64`, so the error comes from `rows.Err()`. The batch is kept in
place of `OUTPUT INSERTED`, because SQL Server refuses an `OUTPUT` with no
`INTO` on a table that has a trigger.

Without `-M`, query mode joined the lines of a query with nothing between
them, so `AS n` at the end of one line and `FROM t` on the next became
`AS nFROM t`. The Go code now keeps the newline between two lines. With `-M`
the lines are joined with a space as before, except after a `--` comment,
which only a newline ends.

## Not done

The other items ask for a feature or a document, or ask a question. They are
templates for other languages, composite types (#426, #427), CHECK
constraints, a configuration file (#341, #400), sqlcommenter, and questions
about templates. [BACKLOG.md](../BACKLOG.md) lists the ones that are bugs.
