// Package state persists last-apply metadata under .pastel/.
package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const DirName = ".pastel"

// State is written after a successful sync.
type State struct {
	PackCoordinate string    `json:"packCoordinate,omitempty"`
	PackName       string    `json:"packName"`
	PackVersion    string    `json:"packVersion"`
	Minecraft      string    `json:"minecraft,omitempty"`
	Loader         string    `json:"loader,omitempty"` // e.g. Fabric
	ModCount       int       `json:"modCount,omitempty"`
	AppliedAt      time.Time `json:"appliedAt"`
	FileCount      int       `json:"fileCount"`
}

// Dir returns the absolute .pastel directory for a server root.
func Dir(serverRoot string) string {
	return filepath.Join(serverRoot, DirName)
}

// Path returns the state.json path.
func Path(serverRoot string) string {
	return filepath.Join(Dir(serverRoot), "state.json")
}

// PIDPath returns the server pid file path.
func PIDPath(serverRoot string) string {
	return filepath.Join(Dir(serverRoot), "server.pid")
}

// HoldPIDPath is the process that keeps the console FIFO open.
func HoldPIDPath(serverRoot string) string {
	return filepath.Join(Dir(serverRoot), "hold.pid")
}

// SupervisorPIDPath is the Pastel process that owns and restarts the server.
func SupervisorPIDPath(serverRoot string) string {
	return filepath.Join(Dir(serverRoot), "supervisor.pid")
}

// ConsoleInPath is the console command transport for a background server.
// On macOS/Linux this is a FIFO; on Windows it is a small file that stores the
// address of an owner-restricted named pipe.
func ConsoleInPath(serverRoot string) string {
	return filepath.Join(Dir(serverRoot), "console.in")
}

// ConsoleLogPath is where the server's stdout/stderr is captured.
func ConsoleLogPath(serverRoot string) string {
	return filepath.Join(Dir(serverRoot), "console.log")
}

// Load reads state or returns nil if missing.
func Load(serverRoot string) (*State, error) {
	data, err := os.ReadFile(Path(serverRoot))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// Save writes state.json.
func Save(serverRoot string, s *State) error {
	if err := os.MkdirAll(Dir(serverRoot), 0o777); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return WriteFile(Path(serverRoot), data)
}

// WriteFile replaces path through a temporary file and a rename. When several
// Unix users share a server folder, the old file may belong to another of them;
// the rename needs only write access to the folder, not to that file.
func WriteFile(path string, data []byte) error {
	tmp := fmt.Sprintf("%s.%d.tmp", path, os.Getpid())
	// A fresh file takes its mode from the umask or the folder's default ACL.
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o666)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// WritePID records a process id for the other Pastel commands to find.
func WritePID(path string, pid int) error {
	return WriteFile(path, []byte(strconv.Itoa(pid)+"\n"))
}
