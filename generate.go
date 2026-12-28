// Package hoteltwin contains generation directives for the service.
package hoteltwin

//go:generate go tool mtc -schema store
//go:generate go tool sqlc generate -f store/sqlc.yaml
//go:generate go tool mtc -tables store
//go:generate go tool mtc
