package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"

	"github.com/concord-consortium/cc-data-cli/internal/config"
	"github.com/concord-consortium/cc-data-cli/internal/dataset"
)

// A spill can hold student data, and Ctrl-C is how a researcher stops a query that runs too long.
func TestQueryRemovesItsSpillFolderWhenInterrupted(t *testing.T) {
	if os.Getenv("CC_DATA_TEST_QUERY_CHILD") == "1" {
		_, _, code := runArgs(t, "query", "--dataset", "learn.concord.org/ds", "SELECT sum(range) FROM range(1000000000000)")
		os.Exit(code)
	}
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no SIGINT to send")
	}
	root, tmp := t.TempDir(), t.TempDir()
	if _, err := dataset.Create(root, dataset.Ref{Portal: config.MustPortal("learn.concord.org"), Name: "ds"}, ""); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	child := exec.Command(exe, "-test.run=^TestQueryRemovesItsSpillFolderWhenInterrupted$")
	child.Env = append(os.Environ(), "CC_DATA_TEST_QUERY_CHILD=1", "CC_DATA_ROOT="+root, "TMPDIR="+tmp)
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- child.Wait() }()

	spills := func() []string {
		m, _ := filepath.Glob(filepath.Join(tmp, "cc-data-duckdb-*"))
		return m
	}
	for deadline := time.Now().Add(30 * time.Second); len(spills()) == 0; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			child.Process.Kill()
			t.Fatal("the query never opened its engine")
		}
	}
	time.Sleep(500 * time.Millisecond)
	if err := child.Process.Signal(syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		child.Process.Kill()
		t.Fatal("the query did not stop on SIGINT")
	}
	if left := spills(); len(left) != 0 {
		t.Errorf("an interrupted query left its spill folder behind: %v", left)
	}
}
