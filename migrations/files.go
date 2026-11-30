// Package migrations contains the schema changes shipped with Half Kilometer.
package migrations

import "embed"

//go:embed *.sql
var files embed.FS

// Read returns the SQL for a shipped migration filename.
func Read(name string) ([]byte, error) {
	return files.ReadFile(name)
}
