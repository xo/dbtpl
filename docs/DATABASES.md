# Databases

dbtpl reaches every database that has a dbmeta model and a driver that `usql`
links. This table lists them. `go generate ./internal/drivers` writes it from
the driver list in `internal/drivers/gen.go`, the schemes of dburl and the
profiles in `dialect/dialect.go`. Do not edit the table by hand.

- Scheme is the scheme of the URL, and the build tag of the driver.
- Dialect is the dbmeta dialect that dburl gives the scheme.
- Tier says how far the generated code was checked. See
  [DIALECTS.md](DIALECTS.md).
- Insert and Upsert say how the generated `Insert` and `Upsert` methods
  write their statements. none means that `Insert` does not read a key back,
  or that the generated code has no `Upsert` method.
- Build says whether a plain `go build` links the driver.

<!-- DATABASES BEGIN -->
| Database | Scheme | Dialect | Tier | Insert | Upsert | Go driver | Build |
| --- | --- | --- | --- | --- | --- | --- | --- |
| ArangoDB | `arangodb` | `arangodb` | provisional | none | none | `github.com/xo/dbimp/arangodb` | default |
| Amazon Athena | `athena` | `athena` | provisional | none | none | `github.com/xo/dbimp/athena` | default |
| Apache Avatica | `avatica` | `avatica` | provisional | none | `merge` | `github.com/xo/dbimp/avatica` | default |
| Google BigQuery | `bigquery` | `bigquery` | provisional | none | `merge` | `github.com/xo/dbimp/bigquery` | default |
| Apache Cassandra and ScyllaDB | `cassandra` | `cassandra` | provisional | none | none | `github.com/xo/cassandra` | default |
| ClickHouse | `clickhouse` | `clickhouse` | provisional | none | none | `github.com/xo/dbimp/clickhouse` | default |
| CockroachDB | `cockroachdb` | `cockroachdb` | provisional | `returning` | `on-conflict` | `github.com/jackc/pgx/v5/stdlib` | default |
| Azure Cosmos DB | `cosmos` | `cosmos` | provisional | none | none | `github.com/xo/dbimp/cosmos` | default |
| Couchbase | `couchbase` | `couchbase` | provisional | none | none | `github.com/xo/dbimp/couchbase` | default |
| CrateDB | `cratedb` | `cratedb` | provisional | `returning` | `on-conflict` | `github.com/jackc/pgx/v5/stdlib` | default |
| Databend | `databend` | `databend` | provisional | none | none | `github.com/xo/dbimp/databend` | default |
| Databricks | `databricks` | `databricks` | provisional | none | `merge` | `github.com/xo/dbimp/databricks` | default |
| Apache Drill | `drill` | `drill` | provisional | none | none | `github.com/xo/dbimp/drill` | default |
| Apache Druid | `druid` | `druid` | provisional | none | none | `github.com/xo/dbimp/druid` | default |
| DuckDB | `duckdb` | `duckdb` | tested | `returning` | `on-conflict` | `github.com/duckdb/duckdb-go/v2` | default |
| Elasticsearch | `elasticsearch` | `elasticsearch` | provisional | none | none | `github.com/xo/dbimp/elasticsearch` | default |
| Exasol | `exasol` | `exasol` | provisional | none | `merge` | `github.com/xo/dbimp/exasol` | default |
| Firebird | `firebirdsql` | `firebirdsql` | provisional | `returning` | `update-or-insert` | `github.com/nakagami/firebirdsql` | default |
| SAP HANA | `hdb` | `hdb` | provisional | none | `upsert-with-primary-key` | `github.com/SAP/go-hdb/driver` | `-tags hdb` |
| Apache Hive | `hive` | `hive` | provisional | none | none | `github.com/xo/dbimp/hive` | default |
| Apache Impala | `impala` | `impala` | provisional | none | none | `github.com/xo/dbimp/hive` | default |
| InfluxDB 3 | `influxdb` | `influxdb` | provisional | none | none | `github.com/xo/dbimp/influxdb` | default |
| InfluxDB (InfluxQL) | `influxql` | `influxql` | provisional | none | none | `github.com/xo/dbimp/influxdb` | default |
| libSQL | `libsql` | `libsql` | provisional | `last-insert-id` | `on-conflict` | `github.com/xo/dbimp/libsql` | default |
| Alibaba MaxCompute | `maxcompute` | `maxcompute` | provisional | none | none | `github.com/xo/dbimp/maxcompute` | default |
| SingleStore | `memsql` | `memsql` | provisional | `last-insert-id` | `on-duplicate-key` | `github.com/go-sql-driver/mysql` | default |
| SQLite3 | `moderncsqlite` | `sqlite3` | tested | `last-insert-id` | `on-conflict` | `modernc.org/sqlite` | default |
| MySQL and MariaDB | `mysql` | `mysql` | tested | `last-insert-id` | `on-duplicate-key` | `github.com/go-sql-driver/mysql` | default |
| Neo4j | `neo4j` | `neo4j` | provisional | none | none | `github.com/xo/dbimp/neo4j` | default |
| OpenSearch | `opensearch` | `opensearch` | provisional | none | none | `github.com/xo/dbimp/opensearch` | default |
| Oracle Database | `oracle` | `oracle` | tested | `returning-into` | `merge` | `github.com/xo/oracle` | default |
| PostgreSQL | `pgx` | `postgres` | tested | `returning` | `on-conflict` | `github.com/jackc/pgx/v5/stdlib` | default |
| Presto | `presto` | `presto` | provisional | none | none | `github.com/xo/dbimp/trino` | default |
| QuestDB | `questdb` | `questdb` | provisional | none | none | `github.com/jackc/pgx/v5/stdlib` | default |
| Amazon Redshift | `redshift` | `redshift` | provisional | none | `merge` | `github.com/jackc/pgx/v5/stdlib` | default |
| rqlite | `rqlite` | `rqlite` | provisional | `last-insert-id` | `on-conflict` | `github.com/xo/dbimp/rqlite` | default |
| Snowflake | `snowflake` | `snowflake` | provisional | none | `merge` | `github.com/xo/dbimp/snowflake` | default |
| Apache Solr | `solr` | `solr` | provisional | none | none | `github.com/xo/dbimp/solr` | default |
| Google Cloud Spanner | `spanner` | `spanner` | provisional | `then-return` | none | `github.com/xo/dbimp/spanner` | default |
| Microsoft SQL Server | `sqlserver` | `sqlserver` | tested | `scope-identity` | `merge` | `github.com/microsoft/go-mssqldb` | default |
| SurrealDB | `surrealdb` | `surrealdb` | provisional | none | none | `github.com/xo/dbimp/surrealdb` | default |
| Alibaba Tablestore | `tablestore` | `tablestore` | provisional | none | none | `github.com/xo/dbimp/tablestore` | default |
| TiDB | `tidb` | `tidb` | provisional | `last-insert-id` | `on-duplicate-key` | `github.com/go-sql-driver/mysql` | default |
| Trino | `trino` | `trino` | provisional | none | none | `github.com/xo/dbimp/trino` | default |
| Vertica | `vertica` | `vertica` | provisional | none | `merge` | `github.com/vertica/vertica-sql-go` | default |
| Vitess | `vitess` | `vitess` | provisional | `last-insert-id` | `on-duplicate-key` | `github.com/go-sql-driver/mysql` | default |
| YDB | `ydb` | `ydb` | provisional | none | none | `github.com/ydb-platform/ydb-go-sdk/v3` | `-tags ydb` |
<!-- DATABASES END -->

## Building with fewer drivers

Each driver is one file in `internal/drivers`, with a build constraint like
the one `usql` uses:

```go
//go:build (!no_drivers || pgx) && !no_pgx
```

A build links every default driver. `-tags no_duckdb` leaves one out.
`-tags 'no_drivers pgx moderncsqlite'` links only the ones it names. SAP HANA and
YDB are linked only when a build names them, as in `usql`.
