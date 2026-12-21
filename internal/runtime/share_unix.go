//go:build darwin || linux

package runtime

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/iamkaf/pastel/internal/state"
)

// sharedGroup reports the group of a server folder that several Unix users
// share: one whose group may write to it.
func sharedGroup(root string) (uint32, bool) {
	info, err := os.Stat(root)
	if err != nil || info.Mode().Perm()&0o020 == 0 {
		return 0, false
	}
	return info.Sys().(*syscall.Stat_t).Gid, true
}

// ShareFolder gives the group of a shared server folder the owner's access to
// every file this user owns there. Minecraft and some mods create files as
// 0600, which would lock the next user out of the world and configs. Only a
// file's owner may change its mode, so each user runs this for their own files.
// Folders that aren't shared are left alone.
func ShareFolder(root string) {
	gid, ok := sharedGroup(root)
	if !ok {
		return
	}
	uid := uint32(os.Geteuid())
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && path == state.Dir(root) {
			return fs.SkipDir // Pastel sets the modes of its own runtime files.
		}
		if !d.IsDir() && !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		st := info.Sys().(*syscall.Stat_t)
		if st.Uid != uid {
			return nil
		}
		if st.Gid != gid {
			_ = os.Lchown(path, -1, int(gid))
		}
		mode := info.Mode()
		perm := mode.Perm()
		// On a file with an ACL, chmod also sets the mask that 0600 cleared.
		if want := perm | (perm&0o700)>>3; want != perm {
			_ = os.Chmod(path, want|mode&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky))
		}
		return nil
	})
}

// CheckSharedFolder fails, naming the files, when this user can't read
// something in a shared server folder. Starting anyway could open the world
// without its level.dat.
func CheckSharedFolder(root string) error {
	if _, ok := sharedGroup(root); !ok {
		return nil
	}
	var locked []string
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if path == state.Dir(root) {
			return fs.SkipDir
		}
		if err != nil || (d.IsDir() || d.Type().IsRegular()) && !canRead(path, d.IsDir()) {
			locked = append(locked, path)
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
		}
		return nil
	})
	if len(locked) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteString("this server folder is shared, but Pastel can't read these files, so it won't start the server:")
	for i, path := range locked {
		if i == 10 {
			fmt.Fprintf(&b, "\n  …and %d more", len(locked)-i)
			break
		}
		rel, _ := filepath.Rel(root, path)
		fmt.Fprintf(&b, "\n  %s (owned by %s)", rel, ownerName(path))
	}
	b.WriteString("\n  Their owner can share them by running ./pastel stop here.")
	return errors.New(b.String())
}

func canRead(path string, dir bool) bool {
	mode := uint32(4) // R_OK
	if dir {
		mode |= 1 // X_OK
	}
	return syscall.Access(path, mode) == nil
}

func ownerName(path string) string {
	info, err := os.Lstat(path)
	if err != nil {
		return "unknown"
	}
	uid := strconv.Itoa(int(info.Sys().(*syscall.Stat_t).Uid))
	if u, err := user.LookupId(uid); err == nil {
		return u.Username
	}
	return "uid " + uid
}
