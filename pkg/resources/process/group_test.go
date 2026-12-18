// Copyright IBM Corp. 2024, 2026
// SPDX-License-Identifier: MPL-2.0

package process

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/shoenig/test/must"
)

// start runs script under sh and kills its whole process tree at the end of
// the test.
func start(t *testing.T, script string) *exec.Cmd {
	cmd := exec.Command("sh", "-c", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	must.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		_ = exec.Command("pkill", "-KILL", "-P", strconv.Itoa(cmd.Process.Pid)).Run()
		_ = cmd.Wait()
	})
	return cmd
}

func comm(t *testing.T, pid int) string {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/comm")
	must.NoError(t, err)
	return strings.TrimSpace(string(b))
}

func TestShimGroup_childLeadsItsOwnGroup(t *testing.T) {
	// with job control on, sh puts a background job in a group of its own:
	// the shim's position under unshare after setpgid(0, 0)
	cmd := start(t, "set -m; sleep 30 & wait")

	pgid, err := ShimGroup(cmd.Process.Pid, 5*time.Second)
	must.NoError(t, err)
	must.NotEq(t, cmd.Process.Pid, pgid)
	must.Eq(t, "sleep", comm(t, pgid))

	group, err := syscall.Getpgid(pgid)
	must.NoError(t, err)
	must.Eq(t, pgid, group)
}

func TestShimGroup_childInParentsGroup(t *testing.T) {
	// without job control the child stays in the wrapper's group: the shim
	// before setpgid, or an older shim that never calls it
	cmd := start(t, "sleep 30 & wait")

	_, err := ShimGroup(cmd.Process.Pid, 200*time.Millisecond)
	must.True(t, errors.Is(err, ErrNoShimGroup))
	must.False(t, errors.Is(err, ErrWrapperExited))
}

func TestShimGroup_noChild(t *testing.T) {
	cmd := start(t, "exec sleep 30")

	_, err := ShimGroup(cmd.Process.Pid, 200*time.Millisecond)
	must.True(t, errors.Is(err, ErrNoShimGroup))
}

func TestShimGroup_wrapperExited(t *testing.T) {
	// a shim that fails before setpgid: the wrapper exits, and the lookup
	// gives up at once instead of waiting out the timeout
	cmd := exec.Command("sh", "-c", "exit 3")
	must.NoError(t, cmd.Start())
	pid := cmd.Process.Pid
	time.Sleep(100 * time.Millisecond) // a zombie until waited for

	began := time.Now()
	_, err := ShimGroup(pid, 5*time.Second)
	must.True(t, errors.Is(err, ErrNoShimGroup))
	must.True(t, errors.Is(err, ErrWrapperExited))
	must.Less(t, time.Second, time.Since(began))
	_ = cmd.Wait()
}

func TestReadStat_commWithSpacesAndParens(t *testing.T) {
	// the command name (the executed file's name) may hold ") (": fields
	// must be read after the last ')'
	sleep, err := exec.LookPath("sleep")
	must.NoError(t, err)
	link := t.TempDir() + "/x) (y"
	must.NoError(t, os.Symlink(sleep, link))

	cmd := exec.Command(link, "30")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	must.NoError(t, cmd.Start())
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	must.Eq(t, "x) (y", comm(t, cmd.Process.Pid))

	ppid, pgrp, ok := readStat(cmd.Process.Pid)
	must.True(t, ok)
	must.Eq(t, os.Getpid(), ppid)
	must.Eq(t, cmd.Process.Pid, pgrp)
}
