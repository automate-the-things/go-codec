package citest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// script returns the absolute path of a file in scripts/.
func script(t *testing.T, name string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("..", "..", "scripts", name))
	if err != nil {
		t.Fatalf("resolve %s: %v", name, err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("no script: %v", err)
	}
	return path
}

func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create the directory of %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func requirePython(t *testing.T) string {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		if os.Getenv("CI_REQUIRE_PYTHON3") == "1" {
			t.Fatalf("python3 not found: %v", err)
		}
		t.Skipf("python3 not found: %v", err)
	}
	return python
}

// listCommand is a stand-in for the toolchain image: it runs the real go
// list for each tag set, with the marker lines ci-affected.py splits on.
const listCommand = `#!/usr/bin/env bash
set -e
for t in "$@"; do
  echo "@@ci-affected tags=$t"
  go list -e -json -tags "$t" ./...
done
`

// selectFor runs `ci-affected.py select` for a change of a/a.go in a module
// of the given files, and returns what it printed. The listing
// script prints the go list output.
func selectFor(t *testing.T, files map[string]string, listing string) string {
	t.Helper()
	python := requirePython(t)
	work, side := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(work, "go.mod"), "module example.com/m\n\ngo 1.27\n", 0o644)
	for name, content := range files {
		writeFile(t, filepath.Join(work, name), content, 0o644)
	}
	golist, changed := filepath.Join(side, "golist"), filepath.Join(side, "changed")
	writeFile(t, golist, listing, 0o755)
	writeFile(t, changed, "a/a.go\n", 0o644)

	cmd := exec.Command(python, "-I", script(t, "ci-affected.py"), "select",
		"--event", "pull_request", "--workdir", work, "--golist-cmd", golist,
		"--changed-file", changed, "--output", filepath.Join(side, "output"))
	cmd.Env = append(os.Environ(), "CI_MERGE_QUEUE=true", "CI_AFFECTED_SELECTION=",
		"GO_BUILD_TAGS=extra", "CI_CORE_TAGS=", "CI_COMPONENTS=", "CI_IT_SHARDS=",
		"CI_AFFECTED_ALL_PATTERN=", "DOCS_ONLY_PATTERN=", "GOFLAGS=", "GOWORK=off", "GOPROXY=off")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("ci-affected.py select: %v\n%s", err, out)
	}
	return string(out)
}

const (
	pkgA     = "package a\n\nconst A = 1\n"
	importsA = "package b\n\nimport \"example.com/m/a\"\n\nconst B = a.A\n"
)

func TestCIAffectedScopesACompleteGraph(t *testing.T) {
	out := selectFor(t, map[string]string{
		"a/a.go": pkgA,
		"b/b.go": importsA,
		"c/c.go": "package c\n",
		// No file builds under the listed tags: not an error of the graph.
		"d/d.go": "//go:build never\n\npackage d\n",
	}, listCommand)
	if !strings.Contains(out, "scoped tests=2/3 tags=extra pkgs=./a ./b\n") {
		t.Errorf("want ./a and its importer ./b selected, got:\n%s", out)
	}
}

func TestCIAffectedRunsEverythingWhenAnImporterDoesNotLoad(t *testing.T) {
	// b imports the changed package, but go list cannot parse its imports
	// and still exits 0.
	out := selectFor(t, map[string]string{
		"a/a.go": pkgA,
		"b/b.go": "package b\n\nimport \"example.com/m/a\n",
		"c/c.go": "package c\n",
	}, listCommand)
	if !strings.Contains(out, "full reason=go list could not load example.com/m/b: ") {
		t.Errorf("want the full suite because b does not load, got:\n%s", out)
	}
}

func TestCIAffectedRunsEverythingOnAnyIncompleteListing(t *testing.T) {
	cases := []struct{ name, fields, reason string }{
		{"package error", `"Error": {"Err": "no such\nembed"}`, "no such embed"},
		{"dependency error", `"DepsErrors": [{"Err": "missing module"}]`, "missing module"},
		{"incomplete only", `"Incomplete": true`, "its listing is incomplete"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			listing := fmt.Sprintf(`#!/usr/bin/env bash
for t in "$@"; do
  echo "@@ci-affected tags=$t"
  cat <<JSON
{"ImportPath": "example.com/m/a", "Dir": "$PWD/a", "Root": "$PWD"}
{"ImportPath": "example.com/m/b", "Dir": "$PWD/b", "Root": "$PWD", %s}
JSON
done
`, tc.fields)
			out := selectFor(t, map[string]string{"a/a.go": pkgA}, listing)
			want := "full reason=go list could not load example.com/m/b: " + tc.reason + "\n"
			if !strings.Contains(out, want) {
				t.Errorf("want %q, got:\n%s", want, out)
			}
		})
	}
}
