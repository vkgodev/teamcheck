package migrations

import "embed"

//go:embed files/*.sql
var FS embed.FS

const Dir = "files"
