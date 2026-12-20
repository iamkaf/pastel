//go:build !windows

package runtime

import (
	"os"
	"testing"
)

// A server started by another user answers kill(pid, 0) with EPERM.
func TestProcessAliveCountsOtherUsersProcesses(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may signal every process")
	}
	if !processAlive(1) {
		t.Fatal("pid 1 belongs to root and is alive")
	}
}
