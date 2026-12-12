// Package drivers links the database drivers of a build of dbtpl, and the
// dbmeta model of each, through one file for each driver that gen.go writes.
//
// Every driver is linked by default. A build leaves one out with the tag
// no_<scheme>, leaves every driver out with no_drivers, and adds one back
// with the tag <scheme>. SAP HANA and YDB are linked only when a build names
// their tag, as usql does.
package drivers

//go:generate go run gen.go
