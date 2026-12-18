## UNRELEASED

BUG FIXES:

* Fixed a bug where signalling a task (`nomad alloc signal`, or a template with `change_mode = "signal"`) killed the task's `unshare` wrapper: a root task was killed and restarted, and a non-root task kept running outside the driver while Nomad started another copy. Signals now go to the shim's process group only. [[GH-XXX](https://github.com/hashicorp/nomad-driver-exec2/pull/XXX)]

SECURITY:

* deps: Update `go.opentelemetry.io/otel` to v1.47.0 (CVE-2026-128085, CVE-2026-128086) [[GH-129](https://github.com/hashicorp/nomad-driver-exec2/pull/129)]

IMPROVEMENTS:

* build: Update Nomad to 2.0.7 [[GH-115](https://github.com/hashicorp/nomad-driver-exec2/pull/115)]
* build: Update Go version to 1.27.1 [[GH-111](https://github.com/hashicorp/nomad-driver-exec2/pull/111)]

## 0.2.0 (September 29, 2026)

FEATURES:

* `exec2` driver now supports `nomad alloc exec` running commands and interactive shells (`nomad alloc exec -t`) inside a running task, as well as Consul and Nomad script health checks. [[GH-102](https://github.com/hashicorp/nomad-driver-exec2/pull/102)]
* Added support for host and CSI volume mounts via Nomad `volume`/`volume_mount` blocks. [[GH-106](https://github.com/hashicorp/nomad-driver-exec2/pull/106)]
* Added `allow_caps` (plugin config), `cap_add` and `cap_drop` (task config) to support Linux ambient capabilities for tasks. [[GH-96](https://github.com/hashicorp/nomad-driver-exec2/pull/96)]

BREAKING CHANGES:

* Task working directory is now explicitly set to `$NOMAD_TASK_DIR`. Jobs using relative args (e.g. `args = ["local/run.sh"]`) must switch to absolute paths (e.g. `command = "${NOMAD_TASK_DIR}/run.sh"`). [[GH-97](https://github.com/hashicorp/nomad-driver-exec2/pull/97)]

IMPROVEMENTS:

* Added optional `work_dir` task config field to override the default CWD. Accepts an absolute path or a path relative to the task directory parent. [[GH-97](https://github.com/hashicorp/nomad-driver-exec2/pull/97)]
* Task memory stats now include RSS on cgroups v2 systems. [[GH-105](https://github.com/hashicorp/nomad-driver-exec2/pull/105)]

BUG FIXES:

* Fixed `permission denied` when a task reads files under `/proc` (e.g. `r:/proc/self/mountinfo`) via an explicit `unveil` entry. [[GH-100](https://github.com/hashicorp/nomad-driver-exec2/pull/100)]
* Fixed tasks failing to start after a host reboot. [[GH-104](https://github.com/hashicorp/nomad-driver-exec2/pull/104)]
* Fixed mount propagation so host mounts remain visible while task-internal mounts stay isolated from the host. [[GH-99](https://github.com/hashicorp/nomad-driver-exec2/pull/99)]
* Fixed `GOMAXPROCS` to prevent Go workloads from being over-threaded against the host CPU capacity. [[GH-98](https://github.com/hashicorp/nomad-driver-exec2/pull/98)]
* Error messages from the `unshare`/`nsenter` shim processes now appear in the allocation logs. [[GH-95](https://github.com/hashicorp/nomad-driver-exec2/pull/95)]

## 0.1.2 (May 12, 2026)

SECURITY:
* Protect logging FIFO from symlink swap attacks (CVE-2026-8052) [GH-87](https://github.com/hashicorp/nomad-driver-exec2/issues/87)

IMPROVEMENTS:
* build: Update Nomad version to 1.11.1. [GH-81](https://github.com/hashicorp/nomad-driver-exec2/pull/81)
* build: Update Go to 1.25.3. [GH-81](https://github.com/hashicorp/nomad-driver-exec2/pull/81)

## 0.1.1 (October 22, 2025)

* build: Update Nomad version to 1.10.2. [GH-71](https://github.com/hashicorp/nomad-driver-exec2/pull/71)
* build: Update Go to 1.24.4. [GH-71](https://github.com/hashicorp/nomad-driver-exec2/pull/71)

SECURITY:

* Ignore setting LD_* environment variables which can lead to privileged code execution. [GH-76](https://github.com/hashicorp/nomad-driver-exec2/pull/76)
* Bump dependencies to latest versions. [GH-64](https://github.com/hashicorp/nomad-driver-exec2/pull/64)
* Bump go to `v1.23.5`. [GH-64](https://github.com/hashicorp/nomad-driver-exec2/pull/65)

## 0.1.0 (October 15, 2024)

GA release of exec2! v0.1.0

## 0.1.0-beta.2 (July 18, 2024)

IMPROVEMENTS:

* Implemented support for setting `oom_score_adj` on a per-task basis. [GH-40](https://github.com/hashicorp/nomad-driver-exec2/pull/40)
* Updated the Linux packaging to install into the default Nomad plugin directory. [GH-39](https://github.com/hashicorp/nomad-driver-exec2/pull/39)

BUG FIXES:

* Fixed a bug where the temp directory created for tasks was not available. [GH-38](https://github.com/hashicorp/nomad-driver-exec2/pull/38)

## 0.1.0-beta.1 (June 5, 2024)

First beta release of initial v0.1.0 version.

## 0.1.0-alpha.2 (May 24, 2024)

Second alpha release of initial v0.1.0 version.
