// Package update checks the latest Bento release and picks the right update
// command for the way this binary was installed.
package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	Repo   = "StarkDroid/Bento-Terminal"
	APIURL = "https://api.github.com/repos/" + Repo + "/releases/latest"

	installSh  = "https://raw.githubusercontent.com/" + Repo + "/main/scripts/install.sh"
	installPs1 = "https://raw.githubusercontent.com/" + Repo + "/main/scripts/install.ps1"
)

type Release struct {
	Version string
	URL     string
	Notes   string
}

type Method struct {
	Name    string
	Command string
}

func Versioned(v string) bool {
	v = Normalize(v)
	switch v {
	case "", "dev", "development", "(devel)":
		return false
	}
	_, ok := parse(v)
	return ok
}

func Normalize(v string) string {
	return strings.TrimPrefix(strings.TrimSpace(v), "v")
}

func Display(v string) string {
	n := Normalize(v)
	if !Versioned(n) {
		return "development build"
	}
	return "v" + n
}

func Newer(current, latest string) bool {
	return Compare(current, latest) < 0
}

func Compare(a, b string) int {
	pa, oka := parse(Normalize(a))
	pb, okb := parse(Normalize(b))
	if !oka || !okb {
		return 0
	}
	for i := range pa.nums {
		switch {
		case pa.nums[i] < pb.nums[i]:
			return -1
		case pa.nums[i] > pb.nums[i]:
			return 1
		}
	}
	switch {
	case pa.pre == "" && pb.pre != "":
		return 1
	case pa.pre != "" && pb.pre == "":
		return -1
	}
	return strings.Compare(pa.pre, pb.pre)
}

type parsed struct {
	nums [3]int
	pre  string
}

func parse(v string) (parsed, bool) {
	var p parsed
	if i := strings.IndexByte(v, '+'); i >= 0 {
		v = v[:i]
	}
	if i := strings.IndexByte(v, '-'); i >= 0 {
		p.pre = v[i+1:]
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) == 0 || len(parts) > len(p.nums) {
		return p, false
	}
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return p, false
		}
		p.nums[i] = n
	}
	return p, true
}

func Check(ctx context.Context, current string) (Release, bool, error) {
	if !Versioned(current) {
		return Release{}, false, nil
	}
	return checkAt(ctx, &http.Client{Timeout: 8 * time.Second}, APIURL, current)
}

func checkAt(ctx context.Context, client *http.Client, url, current string) (Release, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Release{}, false, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "bento-terminal")
	resp, err := client.Do(req)
	if err != nil {
		return Release{}, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Release{}, false, fmt.Errorf("github: %s", resp.Status)
	}
	var body struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
		Body    string `json:"body"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
		return Release{}, false, err
	}
	version := Normalize(body.TagName)
	if !Versioned(version) {
		return Release{}, false, fmt.Errorf("github: invalid release tag %q", body.TagName)
	}
	return Release{Version: version, URL: body.HTMLURL, Notes: body.Body}, Newer(current, version), nil
}

func LaunchPath() string {
	arg := os.Args[0]
	if arg != "" {
		if path, err := exec.LookPath(arg); err == nil {
			return path
		}
		if filepath.IsAbs(arg) {
			return arg
		}
	}
	if exe, err := os.Executable(); err == nil {
		return exe
	}
	return arg
}

func InstalledVersion(path string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "--version").Output()
	if err != nil {
		return "", err
	}
	line := strings.TrimSpace(string(out))
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = strings.TrimSpace(line[:i])
	}
	return Normalize(line), nil
}

func ForExecutable(exe string) Method {
	paths := []string{strings.ToLower(filepath.ToSlash(exe))}
	resolved, resolveErr := filepath.EvalSymlinks(exe)
	if resolveErr == nil {
		paths = append(paths, strings.ToLower(filepath.ToSlash(resolved)))
	}
	joined := strings.Join(paths, "|")

	switch {
	case strings.Contains(joined, "/cellar/bento/") || strings.Contains(joined, "homebrew"):
		return Method{Name: "Homebrew", Command: "brew update && brew upgrade StarkDroid/tap/bento"}
	case strings.Contains(joined, "/scoop/apps/bento/") || (strings.Contains(joined, "scoop") && strings.Contains(joined, "bento")):
		return Method{Name: "Scoop", Command: "scoop update && scoop update bento"}
	case strings.Contains(joined, "winget"):
		return Method{Name: "WinGet", Command: "winget upgrade StarkDroid.Bento --accept-source-agreements --accept-package-agreements"}
	case strings.Contains(joined, "chocolatey"):
		return Method{Name: "Chocolatey", Command: "choco upgrade bento-terminal -y"}
	case strings.Contains(joined, "node_modules") && strings.Contains(joined, "bento-terminal"):
		return Method{Name: "npm", Command: "npm install -g bento-terminal@latest"}
	}

	if isGoBin(exe) || (resolveErr == nil && isGoBin(resolved)) {
		return Method{
			Name:    "Go",
			Command: "go install github.com/" + Repo + "/cmd/bento@latest",
		}
	}

	if runtime.GOOS == "windows" {
		return Method{
			Name:    "installer",
			Command: `powershell -NoProfile -ExecutionPolicy Bypass -Command "irm ` + installPs1 + ` | iex"`,
		}
	}
	return Method{
		Name:    "installer",
		Command: "curl -fsSL " + installSh + " | sh",
	}
}

func isGoBin(exe string) bool {
	dir := filepath.Dir(exe)
	var candidates []string
	if gobin := os.Getenv("GOBIN"); gobin != "" {
		candidates = append(candidates, gobin)
	}
	if gopath := os.Getenv("GOPATH"); gopath != "" {
		for _, p := range filepath.SplitList(gopath) {
			candidates = append(candidates, filepath.Join(p, "bin"))
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, "go", "bin"))
	}
	for _, candidate := range candidates {
		if samePath(dir, candidate) {
			return true
		}
	}
	return false
}

func samePath(a, b string) bool {
	a = filepath.Clean(a)
	b = filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}
