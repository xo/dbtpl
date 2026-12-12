# About django examples

The `django` example is the result of running `dbtpl` against all the supported
databases that Django and `dbtpl` supports, with Django models similar to the
`dbtpl` booktest schema.

## Setup

The example needs Python 3 and `pipenv`, and the headers of MariaDB or MySQL
to build `mysqlclient`. On Arch Linux, the package `mariadb-libs` has them. On
Debian or Ubuntu, the package `libmariadb-dev` has them.

The other drivers need nothing from the system:

- `psycopg` reads PostgreSQL, from the wheel of `psycopg[binary]`.
- `oracledb` reads Oracle without the Oracle Instant Client.
- `mssql-django` reads SQL Server through `mssql-python`, which has its own
  driver. ODBC is not needed.

Install the packages of the Pipfile:

```sh
$ pipenv install
```

Update them:

```sh
$ pipenv update
```

## Run

`gen.sh -a` makes the user and database, makes the schema with Django, and
generates and runs the example. dbrun must run each server, as
[CONTRIBUTING.md](../../CONTRIBUTING.md) says:

```sh
$ ./gen.sh -a -d postgres
```
