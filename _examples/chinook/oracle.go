package main

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/xo/oracle"

	models "github.com/xo/dbtpl/_examples/chinook/oracle"
)

func init() {
	register("oracle", models.SetLogger, func(ctx context.Context, db *sql.DB) error {
		// a track, and its album and artist through their foreign keys
		t, err := models.TrackByTrackid(ctx, db, 1)
		if err != nil {
			return err
		}
		a, err := t.Album(ctx, db)
		if err != nil {
			return err
		}
		ar, err := a.Artist(ctx, db)
		if err != nil {
			return err
		}
		fmt.Printf("track %d: %q, on %q by %q\n", t.Trackid, t.Name, a.Title, ar.Name.String)
		// the lines of an invoice. The Oracle script of upstream has no
		// index on the invoice of a line, so there is no func that reads
		// the lines by their invoice, and the lines are read by their keys.
		for _, id := range []int{1, 2} {
			l, err := models.InvoicelineByInvoicelineid(ctx, db, id)
			if err != nil {
				return err
			}
			lt, err := l.Track(ctx, db)
			if err != nil {
				return err
			}
			fmt.Printf("invoice %d: %v of %q at %v\n", l.Invoiceid, l.Quantity, lt.Name, l.Unitprice)
		}
		// an employee reports to another employee
		e, err := models.EmployeeByEmployeeid(ctx, db, 2)
		if err != nil {
			return err
		}
		boss, err := e.Employee(ctx, db)
		if err != nil {
			return err
		}
		fmt.Printf("employee %d: %s %s reports to %s %s\n", e.Employeeid, e.Firstname, e.Lastname, boss.Firstname, boss.Lastname)
		// an upsert of a row that exists updates it. No row refers to
		// employee 8, because DuckDB refuses to update a row that another
		// row refers to.
		if e, err = models.EmployeeByEmployeeid(ctx, db, 8); err != nil {
			return err
		}
		name := e.Lastname
		e.Lastname = name + " (upserted)"
		if err := e.Upsert(ctx, db); err != nil {
			return err
		}
		if e, err = models.EmployeeByEmployeeid(ctx, db, 8); err != nil {
			return err
		}
		fmt.Printf("employee %d after the upsert: %q\n", e.Employeeid, e.Lastname)
		e.Lastname = name
		return e.Upsert(ctx, db)
	})
}
