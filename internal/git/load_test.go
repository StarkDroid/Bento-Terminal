package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	gitCmd(t, dir, "init", "-b", "main")
	gitCmd(t, dir, "config", "user.email", "bento@example.com")
	gitCmd(t, dir, "config", "user.name", "Bento terminal")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, dir, "add", "README.md")
	gitCmd(t, dir, "commit", "-m", "Initial commit")

	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("hello\nchanged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "new.txt"), []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, dir, "add", "new.txt")

	snap := Load(dir)
	if !snap.Repo || snap.Err != "" {
		t.Fatalf("%+v", snap)
	}
	if snap.Status.Branch != "main" {
		t.Fatalf("branch %q", snap.Status.Branch)
	}
	if snap.Status.Staged != 1 || snap.Status.Unstaged != 1 {
		t.Fatalf("staged=%d unstaged=%d", snap.Status.Staged, snap.Status.Unstaged)
	}
	if len(snap.Commits) != 1 || snap.Commits[0].Subject != "Initial commit" {
		t.Fatalf("commits %+v", snap.Commits)
	}
	if _, ok := snap.Status.Dirty["README.md"]; !ok {
		t.Fatal("README.md should be dirty")
	}
	if _, ok := snap.Status.Dirty["new.txt"]; !ok {
		t.Fatal("new.txt should be dirty")
	}

	gitCmd(t, dir, "stash", "push", "-m", "wip", "--", "README.md")
	stashed := Load(dir)
	if stashed.Status.Stash != 1 {
		t.Fatalf("stash = %d", stashed.Status.Stash)
	}
}

func TestLoadNotRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	snap := Load(t.TempDir())
	if snap.Repo {
		t.Fatal("expected a non-repository")
	}
}

func TestShowRejectsBadHash(t *testing.T) {
	if _, err := Show(t.TempDir(), "not a hash"); err == nil {
		t.Fatal("expected error")
	}
}

func TestDiffModifiedAndUntracked(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	gitCmd(t, dir, "init", "-b", "main")
	gitCmd(t, dir, "config", "user.email", "bento@example.com")
	gitCmd(t, dir, "config", "user.name", "Bento terminal")
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, dir, "add", "main.go")
	gitCmd(t, dir, "commit", "-m", "Initial commit")
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "note.md"), []byte("hello\nworld\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	snap := Load(dir)
	var modified, untracked FileStatus
	for _, f := range snap.Status.Files {
		switch f.Path {
		case "main.go":
			modified = f
		case "note.md":
			untracked = f
		}
	}
	if modified.Path == "" || untracked.Path == "" {
		t.Fatalf("files = %+v", snap.Status.Files)
	}

	patch, err := Diff(dir, modified)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(patch, "+func main() {}") {
		t.Fatalf("modified diff:\n%s", patch)
	}

	patch, err = Diff(dir, untracked)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"new file mode", "+++ b/note.md", "+hello", "+world"} {
		if !strings.Contains(patch, want) {
			t.Fatalf("untracked diff missing %q:\n%s", want, patch)
		}
	}
}

func TestLoadOrdersChangesByRecency(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	gitCmd(t, dir, "init", "-b", "main")
	gitCmd(t, dir, "config", "user.email", "bento@example.com")
	gitCmd(t, dir, "config", "user.name", "Bento terminal")
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitCmd(t, dir, "add", ".")
	gitCmd(t, dir, "commit", "-m", "Initial commit")

	// Touch them out of path order: b is the newest, then c, then a.
	now := time.Now()
	for name, age := range map[string]time.Duration{"a.txt": 3 * time.Hour, "b.txt": time.Minute, "c.txt": time.Hour} {
		when := now.Add(-age)
		if err := os.Chtimes(filepath.Join(dir, name), when, when); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("changed\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// WriteFile updates the mtime, so set the order again after writing.
	for name, age := range map[string]time.Duration{"a.txt": 3 * time.Hour, "b.txt": time.Minute, "c.txt": time.Hour} {
		when := now.Add(-age)
		if err := os.Chtimes(filepath.Join(dir, name), when, when); err != nil {
			t.Fatal(err)
		}
	}

	snap := Load(dir)
	var got []string
	for _, f := range snap.Status.Files {
		got = append(got, f.Path)
	}
	want := "b.txt c.txt a.txt"
	if strings.Join(got, " ") != want {
		t.Fatalf("changes order %q, want %q", strings.Join(got, " "), want)
	}
}

func gitCmd(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
