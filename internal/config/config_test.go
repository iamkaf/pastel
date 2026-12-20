package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	// macOS temp folders sit behind a symlink, and Load resolves it.
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "server.pastel")
	content := `
pack = "com.example.modpacks:example-pack:1.1.0"
memory = "4G"
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Pack != "com.example.modpacks:example-pack:1.1.0" {
		t.Fatal(cfg.Pack)
	}
	if cfg.Xmx() != "4G" {
		t.Fatal(cfg.Xmx())
	}
	if cfg.Root() != dir {
		t.Fatalf("root %s want %s", cfg.Root(), dir)
	}
	// No silent default Maven host.
	if repos := cfg.MavenRepositories(); len(repos) != 0 {
		t.Fatalf("expected empty repositories, got %v", repos)
	}
}

func TestSyncOnRunDefault(t *testing.T) {
	cfg := &Config{}
	if !cfg.ShouldSyncOnRun() {
		t.Fatal("default should sync on run")
	}
	f := false
	cfg.SyncOnRun = &f
	if cfg.ShouldSyncOnRun() {
		t.Fatal("explicit false")
	}
	tr := true
	cfg.SyncOnRun = &tr
	if !cfg.ShouldSyncOnRun() {
		t.Fatal("explicit true")
	}
}

func TestAutoRestartDefault(t *testing.T) {
	cfg := &Config{}
	if !cfg.ShouldAutoRestart() {
		t.Fatal("default should auto restart")
	}
	disabled := false
	cfg.AutoRestart = &disabled
	if cfg.ShouldAutoRestart() {
		t.Fatal("explicit false")
	}
}

func TestWriteSeedsDiscoverableDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "server.pastel")
	if err := Write(WriteOptions{Path: path, Pack: "modrinth:example", Memory: "4G"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "sync_on_run = true") {
		t.Fatalf("expected seeded sync_on_run, got:\n%s", data)
	}
	if !strings.Contains(string(data), "auto_restart = true") {
		t.Fatalf("expected seeded auto_restart, got:\n%s", data)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.ShouldSyncOnRun() {
		t.Fatal("loaded config should sync on run")
	}
	if !cfg.ShouldAutoRestart() {
		t.Fatal("loaded config should auto restart")
	}
}

func TestLoadAddsMissingAutoRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.pastel")
	if err := os.WriteFile(path, []byte(`pack = "modrinth:example"`), 0o640); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.ShouldAutoRestart() {
		t.Fatal("migrated config should auto restart")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "auto_restart = true") != 1 {
		t.Fatalf("expected one appended option, got:\n%s", data)
	}
	if _, err := Load(path); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "auto_restart = true") != 1 {
		t.Fatalf("option must not be appended twice, got:\n%s", data)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o640 {
			t.Fatalf("mode changed to %o", info.Mode().Perm())
		}
	}
}

func TestLoadPreservesDisabledAutoRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.pastel")
	body := "pack = \"modrinth:example\"\nauto_restart = false\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ShouldAutoRestart() {
		t.Fatal("explicit false must be preserved")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != body {
		t.Fatalf("explicit config changed:\n%s", data)
	}
}

func TestRepositoriesList(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "server.pastel")
	content := `
pack = "com.example.modpacks:example-pack:1.1.0"
repositories = [
  "https://maven.example.com/",
  "https://repo.example.org",
  "https://maven.example.com",
]
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	repos := cfg.MavenRepositories()
	if len(repos) != 2 {
		t.Fatalf("want 2 unique repos, got %v", repos)
	}
	if repos[0] != "https://maven.example.com" || repos[1] != "https://repo.example.org" {
		t.Fatalf("order/dedupe: %v", repos)
	}
}

func TestWriteEscapesTOMLStrings(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "server.pastel")
	want := `https://example.invalid/pack"name.mrpack`
	if err := Write(WriteOptions{Path: path, Pack: want, Memory: "4G"}); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Pack != want {
		t.Fatalf("pack = %q, want %q", cfg.Pack, want)
	}
}

// Process command lines name the real folder, so Root must too.
func TestLoadResolvesSymlinkedFolder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need extra privileges on Windows")
	}
	real, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(real, "server.pastel"), []byte("pack = \"p\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "minecraft-server")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(link)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Root() != real {
		t.Fatalf("root %s want %s", cfg.Root(), real)
	}
}
