package main

import (
	"context"
	"database/sql"

	models "github.com/xo/dbtpl/_examples/a_bit_of_everything/sqlite3"
)

func runSqlite3(ctx context.Context, db *sql.DB) error {
	// read and write a row of every type
	if err := roundTrip[models.ABitOfEverything](ctx, db, "a_bit_of_everything", question); err != nil {
		return err
	}
	if err := roundTrip[models.AStrictOfEverything](ctx, db, "a_strict_of_everything", question); err != nil {
		return err
	}
	return nil
}
