# Copyright IBM Corp. 2024, 2026
# SPDX-License-Identifier: MPL-2.0

job "sighup" {
  type = "service"

  constraint {
    attribute = "${attr.kernel.name}"
    value     = "linux"
  }

  group "group" {
    reschedule {
      attempts  = 0
      unlimited = false
    }

    # a signal that ends the task fails the job instead of restarting it
    restart {
      attempts = 0
      mode     = "fail"
    }

    task "sighup" {
      driver = "exec2"

      config {
        command = "python3"
        args    = ["-u", "${NOMAD_TASK_DIR}/sighup.py"]
      }

      resources {
        cpu    = 100
        memory = 32
      }

      template {
        destination = "local/sighup.py"
        data        = <<EOH
import signal

count = 0

def reload(signum, frame):
    global count
    count += 1
    print(f"hup {count}")

signal.signal(signal.SIGHUP, reload)
print("ready")
while True:
    signal.pause()
EOH
      }
    }
  }
}
