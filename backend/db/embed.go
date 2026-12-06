// Package db guarda as migrações SQL embutidas no binário.
package db

import "embed"

//go:embed migrations/*.sql
var Migrations embed.FS
