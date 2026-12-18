// Copyright IBM Corp. 2024, 2026
// SPDX-License-Identifier: MPL-2.0

package process

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// ErrNoShimGroup is returned by ShimGroup when parent has no child that leads
// its own process group within the timeout.
var ErrNoShimGroup = errors.New("no child of the wrapper leads its own process group")

// ErrWrapperExited is returned by ShimGroup, with ErrNoShimGroup, when the
// wrapper has already exited: a task that is no longer running.
var ErrWrapperExited = errors.New("wrapper has exited")

// ShimGroup returns the process group a task's signals must go to: the group
// led by the child of parent (the unshare wrapper), that is the exec2 shim,
// once the shim has made itself a group leader. It waits up to timeout for
// the shim to appear and call setpgid, and gives up at once when the wrapper
// has exited (a shim that failed early).
//
// The wrapper's own group must not be signalled: unshare handles no signals,
// so a signal whose default action is to terminate (SIGHUP, SIGUSR1, ...)
// would kill it while the task carries on.
func ShimGroup(parent int, timeout time.Duration) (int, error) {
	deadline := time.Now().Add(timeout)
	for {
		if pid, ok := groupLeaderChild(parent); ok {
			return pid, nil
		}
		if !running(parent) {
			return 0, fmt.Errorf("%w: %w (pid %d)", ErrNoShimGroup, ErrWrapperExited, parent)
		}
		if time.Now().After(deadline) {
			return 0, fmt.Errorf("%w (wrapper pid %d)", ErrNoShimGroup, parent)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// groupLeaderChild scans /proc for a child of parent whose process group id
// is its own pid.
func groupLeaderChild(parent int) (int, bool) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0, false
	}
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		ppid, pgrp, ok := readStat(pid)
		if ok && ppid == parent && pgrp == pid {
			return pid, true
		}
	}
	return 0, false
}

// running reports whether pid exists and is not a zombie.
func running(pid int) bool {
	state, _, _, ok := stat(pid)
	return ok && state != "Z"
}

// readStat returns the ppid and pgrp fields of /proc/<pid>/stat. The fields
// are read after the last ')', because the command name before it may hold
// spaces and parentheses.
func readStat(pid int) (ppid, pgrp int, ok bool) {
	_, ppid, pgrp, ok = stat(pid)
	return ppid, pgrp, ok
}

func stat(pid int) (state string, ppid, pgrp int, ok bool) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return "", 0, 0, false
	}
	s := string(b)
	i := strings.LastIndexByte(s, ')')
	if i < 0 {
		return "", 0, 0, false
	}
	// after ")": state ppid pgrp ...
	fields := strings.Fields(s[i+1:])
	if len(fields) < 3 {
		return "", 0, 0, false
	}
	ppid, err1 := strconv.Atoi(fields[1])
	pgrp, err2 := strconv.Atoi(fields[2])
	if err1 != nil || err2 != nil {
		return "", 0, 0, false
	}
	return fields[0], ppid, pgrp, true
}
