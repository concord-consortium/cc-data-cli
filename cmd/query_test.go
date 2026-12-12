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
	tmp := t.TempDir()
	child := startQueryChild(t, "TestQueryRemovesItsSpillFolderWhenInterrupted", tmp, nil)
	waitForSpill(t, child, tmp)
	time.Sleep(500 * time.Millisecond)
	if err := child.cmd.Process.Signal(syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	if !child.exits(30 * time.Second) {
		t.Fatal("the query did not stop on SIGINT")
	}
	if left := spills(tmp); len(left) != 0 {
		t.Errorf("an interrupted query left its spill folder behind: %v", left)
	}
}

// Output stuck on a full pipe cannot see the canceled query, so only the second Ctrl-C ends it.
func TestQueryEndsOnASecondInterruptWhenItsOutputIsBlocked(t *testing.T) {
	if os.Getenv("CC_DATA_TEST_QUERY_CHILD") == "1" {
		root := newRootCmd()
		root.SetArgs([]string{"query", "--dataset", "learn.concord.org/ds", "--format", "jsonl", "SELECT range FROM range(1000000000)"})
		if root.Execute() != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no SIGINT to send")
	}
	tmp := t.TempDir()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	child := startQueryChild(t, "TestQueryEndsOnASecondInterruptWhenItsOutputIsBlocked", tmp, w)
	w.Close()
	// Rows are flowing once the first arrives; with nothing reading after it, the pipe fills
	// and the next write blocks.
	if _, err := r.Read(make([]byte, 1)); err != nil {
		child.cmd.Process.Kill()
		t.Fatalf("the query wrote nothing: %v", err)
	}
	time.Sleep(time.Second)
	for range 2 {
		if err := child.cmd.Process.Signal(syscall.SIGINT); err != nil {
			t.Fatal(err)
		}
		time.Sleep(300 * time.Millisecond)
	}
	if !child.exits(10 * time.Second) {
		t.Fatal("two Ctrl-Cs did not end a query whose output was blocked")
	}
}

type queryChild struct {
	cmd  *exec.Cmd
	done chan error
}

func (c *queryChild) exits(within time.Duration) bool {
	select {
	case <-c.done:
		return true
	case <-time.After(within):
		c.cmd.Process.Kill()
		<-c.done
		return false
	}
}

// startQueryChild reruns this test binary as just the named test, in its child role, with a fresh
// dataset and TMPDIR.
func startQueryChild(t *testing.T, test, tmp string, stdout *os.File) *queryChild {
	t.Helper()
	root := t.TempDir()
	if _, err := dataset.Create(root, dataset.Ref{Portal: config.MustPortal("learn.concord.org"), Name: "ds"}, ""); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^"+test+"$")
	cmd.Env = append(os.Environ(), "CC_DATA_TEST_QUERY_CHILD=1", "CC_DATA_ROOT="+root, "TMPDIR="+tmp)
	if stdout != nil {
		cmd.Stdout = stdout
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	c := &queryChild{cmd: cmd, done: make(chan error, 1)}
	go func() { c.done <- cmd.Wait() }()
	return c
}

func spills(tmp string) []string {
	m, _ := filepath.Glob(filepath.Join(tmp, "cc-data-duckdb-*"))
	return m
}

func waitForSpill(t *testing.T, c *queryChild, tmp string) {
	t.Helper()
	for deadline := time.Now().Add(30 * time.Second); len(spills(tmp)) == 0; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			c.cmd.Process.Kill()
			t.Fatal("the query never opened its engine")
		}
	}
}
