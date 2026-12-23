// Package db contains the SQL files of the project, so that one program file has everything.
package db

import "embed"

// Migrations has the database migrations, in order.
//
//go:embed migrations/*.sql
var Migrations embed.FS

// DemoData makes dummy towers, floors and rooms.
//
//go:embed seed/demo.sql
var DemoData string
