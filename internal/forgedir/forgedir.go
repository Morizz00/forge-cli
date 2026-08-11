// Package forgedir manages Forge's per-project runtime directory
// (.forge/): process state, service logs, and local secrets. It is kept
// out of version control regardless of the project's own .gitignore.
package forgedir

import (
	"os"
	"path/filepath"
)

const Name = ".forge"

func Dir(root string) string    { return filepath.Join(root, Name) }
func LogDir(root string) string { return filepath.Join(Dir(root), "logs") }

// Ensure creates .forge/logs and writes a self-contained .gitignore into
// .forge/ the first time it's needed.
func Ensure(root string) error {
	if err := os.MkdirAll(LogDir(root), 0o755); err != nil {
		return err
	}
	gi := filepath.Join(Dir(root), ".gitignore")
	if _, err := os.Stat(gi); os.IsNotExist(err) {
		_ = os.WriteFile(gi, []byte("*\n"), 0o644)
	}
	return nil
}
