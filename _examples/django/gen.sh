#!/bin/bash

# gen.sh generates the example on each database that dbrun runs, and builds
# and runs it. With -a, Django makes the schema from models.py, so -a needs
# the packages of the Pipfile. _examples/dbrun.sh gives the URL of each
# database.
#
#   -a  make the user and database again, and apply the schema with Django
#   -b  build dbtpl first
#   -d  the databases, in quotes (default: mysql oracle postgres sqlite3 sqlserver)
#   -v  verbose output from dbtpl and from the example

SRC=$(realpath $(cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd))

TEST=$(basename $SRC)

APPLY=0
BUILD=0
DATABASES="mysql oracle postgres sqlite3 sqlserver"
ARGS=()

OPTIND=1
while getopts "abd:v" opt; do
case "$opt" in
  a) APPLY=1 ;;
  b) BUILD=1 ;;
  d) DATABASES=$OPTARG ;;
  v) ARGS+=(-v) ;;
esac
done

if [ "$BUILD" = "1" ]; then
  pushd $SRC/../../ &> /dev/null
  (set -x;
    go build
  ) || exit 1
  popd &> /dev/null
fi

DBTPLBIN=$(which dbtpl)
if [ -e $SRC/../../dbtpl ]; then
  DBTPLBIN=$SRC/../../dbtpl
fi
DBTPLBIN=$(realpath $DBTPLBIN)

source $SRC/../dbrun.sh

pushd $SRC &> /dev/null

for TYPE in $DATABASES; do
  DB=$(test_url $TYPE $TEST) || exit 1
  mkdir -p $TYPE
  rm -f $TYPE/*.dbtpl.*
  echo "------------------------------------------------------"
  echo "$TYPE: $DB"
  if [ "$APPLY" = "1" ]; then
    if [[ "$TYPE" = "sqlite3" && -f $TEST.db ]]; then
      (set -ex;
        rm $TEST.db
      ) || exit 1
    fi
    (set -ex;
      $SRC/../createdb.sh -d $TYPE -n $TEST
      ./init.sh -d $TYPE
    ) || exit 1
    if [ -f sql/${TYPE}_data.sql ]; then
      (set -ex;
        usql -f sql/${TYPE}_data.sql $DB
      ) || exit 1
    fi
    if [ -f sql/${TYPE}_post.sql ]; then
      (set -ex;
        usql -f sql/${TYPE}_post.sql $DB
      ) || exit 1
    fi
  fi
  (set -ex;
    $DBTPLBIN schema $DB -o $TYPE             ${ARGS[@]} --go-initialism ISBN
    $DBTPLBIN schema $DB -o $TYPE -t createdb ${ARGS[@]} --createdb-fmt=""
    $DBTPLBIN schema $DB -o $TYPE -t json     ${ARGS[@]}
    $DBTPLBIN schema $DB -o $TYPE -t yaml     ${ARGS[@]}
    $DBTPLBIN schema $DB -o $TYPE -t dot      ${ARGS[@]}
    $DBTPLBIN schema $DB -o $TYPE -t mermaid  ${ARGS[@]}
    go build ./$TYPE
    go build
    ./$TEST -dsn $DB ${ARGS[@]}
  ) || exit 1
done

popd &> /dev/null
