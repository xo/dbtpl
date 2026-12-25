# Decisions

Each decision is one file, named for its number and its title. A decision
opens with its status. `Decided` means it stands. `Amended by D<n>` means
read both. `Superseded by D<n>` means read the other one.

`TestTheDecisionIndexIsComplete` checks this table against the files, and
prints the row to add.

| Decision | Title | Status |
| --- | --- | --- |
| [D001](D001-dbtpl-is-set-up-for-coding-agents-like-every-xo-repository.md) | dbtpl is set up for coding agents like every xo repository | Decided |
| [D002](D002-dbmeta-is-the-only-source-of-metadata.md) | dbmeta is the only source of metadata | Decided |
| [D003](D003-a-dialect-profile-says-how-generated-sql-is-written.md) | A dialect profile says how generated SQL is written | Decided |
| [D004](D004-dbtpl-links-the-drivers-that-usql-links.md) | dbtpl links the drivers that usql links | Decided |
| [D005](D005-query-mode-reads-a-query-through-a-view-or-a-describe.md) | Query mode reads a query through a view or a describe | Decided |
| [D006](D006-ox-reads-the-glob-flag-through-a-type-of-its-own.md) | ox reads the glob flag through a type of its own | Decided |
| [D007](D007-the-prose-test-covers-the-files-rewritten-for-the-move.md) | The prose test covers the files rewritten for the move | Decided |
| [D008](D008-the-site-is-a-repository-of-its-own.md) | The site is a repository of its own | Decided |
| [D009](D009-sqlite-parameters-stay-numbered.md) | SQLite parameters stay numbered | Decided |
| [D010](D010-the-five-tested-databases-ran-again-after-the-move.md) | The five tested databases ran again after the move | Decided |
| [D011](D011-the-northwind-example-is-the-dbmeta-fixture.md) | The northwind example is the dbmeta fixture | Decided |
| [D012](D012-the-open-issues-were-checked-against-the-new-code.md) | The open issues were checked against the new code | Decided |
| [D013](D013-a-bit-of-everything-reads-and-writes-every-type.md) | a_bit_of_everything reads and writes every type | Decided |
| [D014](D014-generated-code-uses-the-standard-uuid-package.md) | Generated code uses the standard uuid package | Decided |
| [D015](D015-pgx-is-the-one-postgresql-driver.md) | pgx is the one PostgreSQL driver | Decided |
| [D016](D016-modernc-is-the-one-sqlite3-driver.md) | modernc is the one SQLite3 driver | Decided |
| [D017](D017-the-northwind-example-runs-on-nine-databases.md) | The northwind example runs on nine databases | Decided |
| [D018](D018-generated-code-uses-the-types-of-the-driver.md) | Generated code uses the types of the driver where it must | Decided |
| [D019](D019-the-booktest-example-reads-the-booktest-fixture.md) | The booktest example reads the booktest fixture of dbmeta | Decided |
| [D020](D020-a-table-function-returns-its-rows.md) | A function that returns a table returns its rows | Amended by D030 |
| [D021](D021-duckdb-is-tested.md) | DuckDB is tested | Decided |
| [D022](D022-an-insert-reads-the-key-by-a-unique-index.md) | An insert reads the key again by a unique index | Decided |
| [D023](D023-a-sqlite-function-column-takes-the-type-of-the-function.md) | A SQLite function column takes the type of the function | Decided |
| [D024](D024-firebird-and-hana-upsert-with-their-own-statements.md) | Firebird and SAP HANA upsert with their own statements | Decided |
| [D025](D025-a-duckdb-macro-takes-and-returns-any.md) | A DuckDB macro takes and returns any value | Decided |
| [D026](D026-booktest-is-generated-on-sap-hana-and-firebird.md) | Booktest is generated on SAP HANA and Firebird | Decided |
| [D027](D027-a-mermaid-template-draws-the-schema-for-zuzu.md) | A Mermaid template draws the schema for zuzu | Decided |
| [D028](D028-the-chinook-example-runs-on-nine-databases.md) | The chinook example runs on nine databases | Decided |
| [D029](D029-reserved-words-and-table-functions-come-from-dbmeta.md) | Reserved words and table functions come from dbmeta | Decided |
| [D030](D030-a-func-that-reads-many-rows-returns-an-iterator.md) | A func that reads many rows returns an iterator | Decided. Amends D020 |
| [D031](D031-a-release-updates-homebrew-apt-and-rpm.md) | A release updates Homebrew, apt and rpm | Decided |
| [D032](D032-a-createdb-script-runs-on-duckdb-firebird-and-sap-hana.md) | A createdb script runs on DuckDB, Firebird and SAP HANA | Decided |
| [D033](D033-a-createdb-script-writes-a-view-after-the-views-it-reads.md) | A createdb script writes a view after the views it reads | Decided |
| [D034](D034-a-createdb-script-runs-on-oracle-postgresql-and-sql-server.md) | A createdb script runs on Oracle, PostgreSQL and SQL Server | Decided |
| [D035](D035-the-release-workflow-publishes-the-release.md) | The release workflow publishes the release | Decided |
| [D036](D036-cosmos-db-gets-row-types-only.md) | Cosmos DB gets row types only | Decided |
