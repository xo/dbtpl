package main

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/microsoft/go-mssqldb"

	models "github.com/xo/dbtpl/_examples/northwind/sqlserver"
)

func init() {
	register("sqlserver", models.SetLogger, func(ctx context.Context, db *sql.DB) error {
		p, err := models.ProductByProductID(ctx, db, 16)
		if err != nil {
			return err
		}
		fmt.Printf("product %d: %q\n", p.ProductID, p.ProductName)
		// a category has a text LOB and a binary LOB
		c, err := models.CategoryByCategoryID(ctx, db, 1)
		if err != nil {
			return err
		}
		fmt.Printf("category %d: %q, %q, a picture of %d bytes\n", c.CategoryID, c.CategoryName, c.Description.String, len(c.Picture))
		return nil
	})
}
