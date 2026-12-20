package state

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// In a shared server folder the old file may belong to another user and be
// unwritable to us; replacing it must still work.
func TestWriteFileReplacesUnwritableFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows refuses to replace a read-only file")
	}
	path := filepath.Join(t.TempDir(), "server.pid")
	if err := os.WriteFile(path, []byte("1\n"), 0o444); err != nil {
		t.Fatal(err)
	}
	if err := WritePID(path, 42); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "42\n" {
		t.Fatalf("got %q", data)
	}
}
