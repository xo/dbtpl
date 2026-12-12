#!/bin/bash

# gen.sh generates the booktest example from the booktest fixture of dbmeta,
# and builds and runs it.
#
# dbrun, which the dbmeta repository builds, makes the database and gives its
# URL. Each database must be running under dbrun, and DBMETA_OWNER_NAME must
# name the owner of the servers, as CONTRIBUTING.md says. The fixture has empty
# tables, and the example inserts its own rows.
#
#   -a  build the fixture again with dbrun fixture booktest
#   -b  build dbtpl first
#   -d  the databases, in quotes (default: every database of the fixture)
#   -v  verbose output from dbtpl and from the example
#   -D  debug output from dbtpl

SRC=$(realpath $(cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd))

TEST=$(basename $SRC)

APPLY=0
BUILD=0
DATABASES="duckdb mariadb mysql oracle postgres sqlite3 sqlserver"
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
    go build
  )
  popd &> /dev/null
fi

DBTPLBIN=$(which dbtpl)
if [ -e $SRC/../../dbtpl ]; then
  DBTPLBIN=$SRC/../../dbtpl
fi
DBTPLBIN=$(realpath $DBTPLBIN)

# dsn prints the URL of the booktest database on the server of a type. dbrun
# gives the URL of the server, and the fixture is the database booktest on it.
# On Oracle the fixture is the user booktest, which has the password of the
# administrator, and the example connects as that user.
dsn() {
  local url
  url=$(dbrun dsn $1 | tail -1 | awk '{print $2}')
  case $1 in
    mysql|mariadb) echo "${url%/}/$TEST" ;;
    postgres)  echo "$url" | sed -e "s|/postgres?|/$TEST?|" ;;
    sqlserver) echo "$url" | sed -e "s|database=master|database=$TEST|" ;;
    sqlite3)   echo "moderncsqlite:$(dirname ${url#sqlite3:})/$TEST.db" ;;
    duckdb)    echo "duckdb:$(dirname ${url#duckdb:})/$TEST.duckdb" ;;
    oracle)    echo "$url" | sed -e "s|^oracle://[^:]*:|oracle://$TEST:|" ;;
  esac
}

pushd $SRC &> /dev/null

for TYPE in $DATABASES; do
  DB=$(dsn $TYPE)
  if [ -z "$DB" ]; then
    echo "$TYPE has no URL. Start it with: dbrun start $TYPE"
    exit 1
  fi
  mkdir -p $TYPE
  rm -f $TYPE/*.dbtpl.*
  echo "------------------------------------------------------"
  echo "$TYPE: $DB"
  if [ "$APPLY" = "1" ]; then
    (set -ex;
      dbrun fixture $TEST $TYPE
    )
  fi
  (set -ex;
    $DBTPLBIN schema $DB -o $TYPE             ${ARGS[@]} --go-initialism ISBN
    $DBTPLBIN schema $DB -o $TYPE -t createdb ${ARGS[@]} --createdb-fmt=""
    $DBTPLBIN schema $DB -o $TYPE -t json     ${ARGS[@]}
    $DBTPLBIN schema $DB -o $TYPE -t yaml     ${ARGS[@]}
    $DBTPLBIN schema $DB -o $TYPE -t dot      ${ARGS[@]}
    $DBTPLBIN query $DB ${ARGS[@]} < sql/${TYPE}_query.sql \
      --go-initialism ISBN \
      -o $TYPE \
      -M \
      -B \
      -2 \
      -T AuthorBookResult \
      --type-comment='{{ . }} is the result of a search.'
    go build ./$TYPE
  ) || exit 1
done

# the program links the code of every database, so it builds after all of it
# is generated
(set -x;
  go build
) || exit 1

for TYPE in $DATABASES; do
  DB=$(dsn $TYPE)
  echo "------------------------------------------------------"
  echo "$TYPE: $DB"
  (set -ex;
    ./$TEST -type $TYPE -dsn $DB ${ARGS[@]}
    usql -c 'select * from books;' $DB
  )
done

popd &> /dev/null
