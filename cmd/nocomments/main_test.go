package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type repo struct {
	t   *testing.T
	dir string
}

func newRepo(t *testing.T) *repo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	r := &repo{t: t, dir: t.TempDir()}
	r.git("init", "-q")
	return r
}

func (r *repo) git(args ...string) {
	r.t.Helper()
	cmd := exec.CommandContext(r.t.Context(), "git", args...)
	cmd.Dir = r.dir
	if out, err := cmd.CombinedOutput(); err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func (r *repo) write(name, content string) {
	r.t.Helper()
	path := filepath.Join(r.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		r.t.Fatal(err)
	}
}

func (r *repo) track(name, content string) {
	r.t.Helper()
	r.write(name, content)
	r.git("add", name)
}

func (r *repo) run(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, r.dir, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestRunReportsEveryViolationAsFileLineText(t *testing.T) {
	r := newRepo(t)
	r.track("a.go", lines("package a", "", "// explains a", "var A = 1"))
	r.track("s/run.sh", lines("#!/bin/sh", "echo hi # why"))
	code, out, _ := r.run()
	want := "a.go:3: // explains a\ns/run.sh:2: # why\n"
	if code != exitViolations || out != want {
		t.Fatalf("exit %d, stdout:\n%s\nwant exit %d, stdout:\n%s", code, out, exitViolations, want)
	}
}

func TestRunIgnoresUntrackedFiles(t *testing.T) {
	r := newRepo(t)
	r.track("a.go", lines("package a"))
	r.write("scratch.go", lines("package a", "// untracked"))
	if code, out, errOut := r.run(); code != exitClean {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
}

func TestRunWithABaselineOnlyFailsOnNewOrStaleEntries(t *testing.T) {
	r := newRepo(t)
	r.track("a.go", lines("package a", "", "// legacy", "var A = 1"))
	if code, _, errOut := r.run("-write-baseline"); code != exitClean {
		t.Fatalf("write-baseline exit %d: %s", code, errOut)
	}
	r.git("add", defaultBaseline)

	if code, out, _ := r.run("-baseline", defaultBaseline); code != exitClean {
		t.Fatalf("a baselined tree failed: %s", out)
	}

	r.track("a.go", lines("package a", "", "var B = 2", "", "// legacy", "var A = 1"))
	if code, out, _ := r.run("-baseline", defaultBaseline); code != exitClean {
		t.Fatalf("moving a baselined comment failed: %s", out)
	}

	r.track("a.go", lines("package a", "", "// legacy", "var A = 1 // new"))
	code, out, _ := r.run("-baseline", defaultBaseline)
	if code != exitViolations || out != "a.go:4: // new\n" {
		t.Fatalf("a new comment: exit %d, stdout %q", code, out)
	}

	r.track("a.go", lines("package a", "", "var A = 1"))
	code, out, _ = r.run("-baseline", defaultBaseline)
	if code != exitViolations || !strings.Contains(out, "a.go: baseline entry "+commentHash("// legacy")+" no longer matches") {
		t.Fatalf("a removed comment: exit %d, stdout %q", code, out)
	}
}

func TestRunRejectsAMissingBaseline(t *testing.T) {
	r := newRepo(t)
	r.track("a.go", lines("package a"))
	if code, _, errOut := r.run("-baseline", "absent.json"); code != exitUsage || !strings.Contains(errOut, "absent.json") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
}

func TestRunOutsideAGitRepositoryIsAUsageError(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	var stdout, stderr bytes.Buffer
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	if code := run(nil, dir, &stdout, &stderr); code != exitUsage {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
}

func TestStatsCountCommentsPerLanguage(t *testing.T) {
	r := newRepo(t)
	r.track("a.go", lines("//go:build linux", "", "package a", "", "// prose"))
	_, _, errOut := r.run("-stats")
	if !strings.Contains(errOut, "go                 1         2           1           1") {
		t.Fatalf("stats:\n%s", errOut)
	}
}
