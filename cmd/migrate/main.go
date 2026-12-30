package main

import (
	"example.com/hotel-twin/store/migrations"
	"github.com/everything-dies/mechanization-takes-command/platform/host"
)

func main() { host.MigrateMain(migrations.Files) }
