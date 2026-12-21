//go:build darwin || linux

package runtime

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iamkaf/pastel/internal/state"
)

func sharedRoot(t *testing.T, perm os.FileMode) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Chmod(root, perm); err != nil {
		t.Fatal(err)
	}
	return root
}

func writeMode(t *testing.T, path string, perm os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, perm); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, perm); err != nil {
		t.Fatal(err)
	}
}

func permOf(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

// Minecraft writes level.dat as 0600; the next user in the group must read it.
func TestShareFolderGivesTheGroupTheOwnersAccess(t *testing.T) {
	root := sharedRoot(t, 0o2775)
	level := filepath.Join(root, "world", "level.dat")
	writeMode(t, level, 0o600)
	fifo := state.ConsoleInPath(root)
	writeMode(t, fifo, 0o620)

	ShareFolder(root)

	if got := permOf(t, level); got != 0o660 {
		t.Errorf("level.dat mode = %o, want 660", got)
	}
	if got := permOf(t, filepath.Dir(level)); got != 0o770 {
		t.Errorf("world mode = %o, want 770", got)
	}
	if got := permOf(t, fifo); got != 0o620 {
		t.Errorf(".pastel file mode = %o, want 620 untouched", got)
	}
}

func TestShareFolderLeavesUnsharedFoldersAlone(t *testing.T) {
	root := sharedRoot(t, 0o755)
	level := filepath.Join(root, "world", "level.dat")
	writeMode(t, level, 0o600)

	ShareFolder(root)

	if got := permOf(t, level); got != 0o600 {
		t.Errorf("level.dat mode = %o, want 600", got)
	}
}

func TestCheckSharedFolderNamesUnreadableFiles(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads every file")
	}
	root := sharedRoot(t, 0o2775)
	writeMode(t, filepath.Join(root, "world", "level.dat"), 0o000)
	writeMode(t, filepath.Join(root, "server.properties"), 0o664)

	err := CheckSharedFolder(root)
	if err == nil || !strings.Contains(err.Error(), filepath.Join("world", "level.dat")) {
		t.Fatalf("err = %v, want it to name world/level.dat", err)
	}
	if strings.Contains(err.Error(), "server.properties") {
		t.Errorf("err names a readable file: %v", err)
	}
}
