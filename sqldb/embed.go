package sqldb

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed postgresql/migrations/*.sql
var pgMigrationFiles embed.FS

var (
	PgMigrationFS = mustSub(pgMigrationFiles, "postgresql/migrations")
)

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(fmt.Sprintf("Unexpected error: invalid migrations path %#q: %s", dir, err.Error()))
	}
	return sub
}
