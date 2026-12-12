---
paths:
  - "internal/cgroup/**"
  - "internal/slots/**"
  - "internal/procfs/**"
  - "internal/procs/**"
  - "internal/helper/**"
  - "internal/sampler/**"
  - "**/*_linux.go"
  - "**/*_linux_test.go"
---

# Linux

- Each user has a daemon of their own, which reads and signals only what that user may.
- A daemon learns of the runs of other users only through the slots they hold.
- Test files for Linux alone do not run on the Mac. Run the tests in the Linux container as well.
- Root reads every process environment, so the tests of the unprivileged helper skip as root.
