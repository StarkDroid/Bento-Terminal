package files

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadedDirsFollowsExpansion(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "x.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	tree, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	dirs := tree.LoadedDirs()
	if len(dirs) != 1 || dirs[0] != dir {
		t.Fatalf("before expanding: %v", dirs)
	}
	tree.Expand(0)
	dirs = tree.LoadedDirs()
	if len(dirs) != 2 || dirs[0] != dir || dirs[1] != filepath.Join(dir, "sub") {
		t.Fatalf("after expanding: %v", dirs)
	}
}

func TestRefreshToleratesRemovedDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	tree, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	tree.Expand(0)
	if err := os.RemoveAll(filepath.Join(dir, "sub")); err != nil {
		t.Fatal(err)
	}
	if err := tree.Refresh(); err != nil {
		t.Fatalf("a removed loaded dir should not fail the refresh: %v", err)
	}
	if rows := tree.Rows(); len(rows) != 0 {
		t.Fatalf("rows %+v", rows)
	}
}
