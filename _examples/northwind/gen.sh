#!/bin/bash

# gen.sh generates the northwind example from the northwind fixture of dbmeta.
#
# dbrun, which the dbmeta repository builds, makes the database and gives its
# URL. Each database must be running under dbrun, and DBMETA_OWNER_NAME must
# name the owner of the servers, as CONTRIBUTING.md says.
#
#   -a  build the fixture again with dbrun fixture northwind
#   -b  build dbtpl first
#   -d  the databases, in quotes (default: every database of the fixture)
#   -v  verbose output from dbtpl and from the example
#   -D  debug output from dbtpl
#
# The driver of SAP HANA is linked only with the build tag hdb, so -b builds
# dbtpl with it, and gen.sh builds the example with it.

SRC=$(realpath $(cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd))

TEST=$(basename $SRC)

APPLY=0
BUILD=0
DATABASES="duckdb firebird hana mariadb mysql oracle postgres sqlite3 sqlserver"
ARGS=()

OPTIND=1
while getopts "abd:vD" opt; do
case "$opt" in
  a) APPLY=1 ;;
  b) BUILD=1 ;;
  d) DATABASES=$OPTARG ;;
  v) ARGS+=(-v) ;;
  D) ARGS+=(-D) ;;
esac
done

if [ -z "$DBMETA_OWNER_NAME" ]; then
  echo "error: DBMETA_OWNER_NAME is not set"
  exit 1
fi

if [ "$BUILD" = "1" ]; then
  pushd $SRC/../../ &> /dev/null
  (set -x;
    go build -tags hdb
  ) || exit 1
  popd &> /dev/null
fi

DBTPLBIN=$(which dbtpl)
if [ -e $SRC/../../dbtpl ]; then
  DBTPLBIN=$SRC/../../dbtpl
fi
DBTPLBIN=$(realpath $DBTPLBIN)

# dsn prints the URL of the northwind database on the server of a type. dbrun
# gives the URL of the server, and the fixture is the database northwind on
# it. On Oracle and SAP HANA the fixture is the schema northwind, which -s
# names. Firebird has no schema, so the fixture is in the database of dbrun.
dsn() {
  local url
  url=$(dbrun dsn $1 | tail -1 | awk '{print $2}')
  case $1 in
    mysql|mariadb) echo "${url%/}/$TEST" ;;
    postgres)  echo "$url" | sed -e "s|/postgres?|/$TEST?|" ;;
    sqlserver) echo "$url" | sed -e "s|database=master|database=$TEST|" ;;
    sqlite3)   echo "moderncsqlite:$(dirname ${url#sqlite3:})/$TEST.db" ;;
    duckdb)    echo "duckdb:$(dirname ${url#duckdb:})/$TEST.duckdb" ;;
    oracle|firebird|hana) echo "$url" ;;
  esac
}

pushd $SRC &> /dev/null

for TYPE in $DATABASES; do
  DB=$(dsn $TYPE)
  if [ -z "$DB" ]; then
    echo "$TYPE has no URL. Start it with: dbrun start $TYPE"
    exit 1
  fi
  SCHEMA=()
  case $TYPE in
    oracle|hana) SCHEMA=(-s $TEST) ;;
    # Firebird has no schemas, and the booktest and chinook fixtures share
    # the database
    firebird) SCHEMA=(-e authors -e books -e say_hello -e books_by_author
      -e album -e artist -e customer -e employee -e genre -e invoice
      -e invoice_line -e media_type -e playlist -e playlist_track -e track) ;;
  esac
  mkdir -p $TYPE
  rm -f $TYPE/*.dbtpl.*
  echo "------------------------------------------------------"
  echo "$TYPE: $DB"
  if [ "$APPLY" = "1" ]; then
    (set -ex;
      dbrun fixture $TEST $TYPE
    ) || exit 1
  fi
  (set -ex;
    $DBTPLBIN schema $DB -o $TYPE ${SCHEMA[@]}             ${ARGS[@]}
    $DBTPLBIN schema $DB -o $TYPE ${SCHEMA[@]} -t createdb ${ARGS[@]} --createdb-fmt=""
    $DBTPLBIN schema $DB -o $TYPE ${SCHEMA[@]} -t json     ${ARGS[@]}
    $DBTPLBIN schema $DB -o $TYPE ${SCHEMA[@]} -t yaml     ${ARGS[@]}
    $DBTPLBIN schema $DB -o $TYPE ${SCHEMA[@]} -t dot      ${ARGS[@]}
    $DBTPLBIN schema $DB -o $TYPE ${SCHEMA[@]} -t mermaid  ${ARGS[@]}
    go build -tags hdb ./$TYPE
    go build -tags hdb
    ./$TEST -type $TYPE -dsn $DB ${ARGS[@]}
  ) || exit 1
done

popd &> /dev/null
