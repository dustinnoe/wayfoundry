package store

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSQLiteOwnerLock_InProcessAndSubprocessHardKill(t *testing.T) {
	if os.Getenv("WF_TEST_LOCK_HELPER") == "1" {
		dbPath := os.Getenv("WF_TEST_LOCK_DB")
		artRoot := os.Getenv("WF_TEST_LOCK_ART")
		st, err := OpenSQLite(dbPath, artRoot, false)
		if err != nil {
			fmt.Fprintf(os.Stderr, "helper open failed: %v\n", err)
			os.Exit(2)
		}
		fmt.Printf("LOCKED epoch=%d\n", st.OwnerEpoch())
		// Stay alive holding lock until killed by parent (keep st reachable).
		time.Sleep(time.Hour)
		_ = st.Close()
		os.Exit(0)
	}

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "runtime.db")
	artRoot := filepath.Join(dir, "artifacts")

	// 1. Same-process exclusion + clean release.
	s1, err := OpenSQLite(dbPath, artRoot, false)
	if err != nil {
		t.Fatalf("OpenSQLite s1: %v", err)
	}
	if _, err := OpenSQLite(dbPath, artRoot, false); !errors.Is(err, ErrStoreLocked) {
		t.Fatalf("expected ErrStoreLocked for second in-process writer, got %v", err)
	}
	epoch1 := s1.OwnerEpoch()
	if err := s1.Close(); err != nil {
		t.Fatalf("Close s1: %v", err)
	}

	// 2. Real subprocess acquires lock, blocks parent, then hard-killed (SIGKILL / TerminateProcess).
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	cmd := exec.Command(exe, "-test.run=^TestSQLiteOwnerLock_InProcessAndSubprocessHardKill$")
	cmd.Env = append(os.Environ(),
		"WF_TEST_LOCK_HELPER=1",
		"WF_TEST_LOCK_DB="+dbPath,
		"WF_TEST_LOCK_ART="+artRoot,
	)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("Start helper: %v", err)
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()

	readyCh := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(stdout)
		if sc.Scan() {
			readyCh <- sc.Text()
		}
		close(readyCh)
	}()

	select {
	case line := <-readyCh:
		if !strings.HasPrefix(line, "LOCKED ") {
			t.Fatalf("unexpected helper output: %q", line)
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("timed out waiting for helper process to acquire lock")
	}

	// Competing writer while helper is alive MUST fail fast with ErrStoreLocked.
	if sBad, err := OpenSQLite(dbPath, artRoot, false); !errors.Is(err, ErrStoreLocked) {
		if sBad != nil {
			_ = sBad.Close()
		}
		t.Fatalf("expected ErrStoreLocked while live subprocess holds lock, got %v", err)
	}

	// Hard kill helper without graceful Close().
	if err := cmd.Process.Kill(); err != nil {
		t.Fatalf("Kill helper: %v", err)
	}
	_ = cmd.Wait()

	// Lock file remains on disk, yet OS kernel has released the lock; reopen MUST succeed.
	if _, err := os.Stat(dbPath + ".lock"); err != nil {
		t.Fatalf("expected lock file to exist after hard kill: %v", err)
	}
	s2, err := OpenSQLite(dbPath, artRoot, false)
	if err != nil {
		t.Fatalf("expected OpenSQLite to succeed after hard kill, got %v", err)
	}
	defer s2.Close()
	if s2.OwnerEpoch() <= epoch1+1 {
		t.Fatalf("expected incremented owner_epoch after helper + reopen, got %d (initial %d)", s2.OwnerEpoch(), epoch1)
	}
}
