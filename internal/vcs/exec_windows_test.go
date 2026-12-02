package vcs

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

// A tool killed on timeout must not leave its children running in the working folder (the CI failure of
// TestGitLFSNoLoginNoHang: git-lfs and a credential manager kept the folder busy). ping is cmd's child here and
// would hold the folder for 30 s.
func TestRunTreeEndsChildren(t *testing.T) {
	dir, err := os.MkdirTemp("", "runtree")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "cmd", "/c", "ping -n 30 127.0.0.1 >nul")
	cmd.Dir = dir
	cmd.WaitDelay = 300 * time.Millisecond
	hideWindow(cmd)
	start := time.Now()
	RunTree(cmd)
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("RunTree took %s", took)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		err := os.RemoveAll(dir)
		if err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the folder is still in use after the tool was killed: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
