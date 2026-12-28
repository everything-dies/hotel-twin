package main

import (
	"example.com/hotel-twin/app"
	"example.com/hotel-twin/service"
	"example.com/hotel-twin/store/migrations"
	"github.com/everything-dies/mechanization-takes-command/platform/host"
	"github.com/everything-dies/mechanization-takes-command/platform/postgres"
)

func main() {
	host.Main(service.NewServiceWithServices, service.OutboxPolicies, app.ConfiguredServices, postgres.WithMigrations(migrations.Files))
}
