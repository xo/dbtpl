//go:build hdb

package main

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"

	_ "github.com/SAP/go-hdb/driver"

	models "github.com/xo/dbtpl/_examples/northwind/hana"
)

func init() {
	register("hana", models.SetLogger, func(ctx context.Context, db *sql.DB) error {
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
		// a function that returns a table gives its rows
		products, err := models.TenMostExpensiveProducts(ctx, db)
		if err != nil {
			return err
		}
		// an hdb.Decimal is a big.Rat
		price := (*big.Rat)(&products[0].UnitPrice).FloatString(2)
		fmt.Printf("the most expensive of %d products: %q at %s\n", len(products), products[0].TenMostExpensiveProducts, price)
		return nil
	})
}
