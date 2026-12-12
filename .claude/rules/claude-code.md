---
paths:
  - "cmd/heavy/**"
  - "hooks/**"
  - "monitors/**"
  - "internal/sessionstart/**"
  - "internal/current/**"
  - "internal/monitor/**"
---

# Claude Code

- A resumed session never gets a new search path. Nothing that changes with an update belongs into an env file.
- Claude Code starts no plugin monitors in print mode and does not restart them on a plugin reload. Only the monitor's standard output reaches the session.
- A session that loads this checkout as its plugin runs the monitor of that build. Only a new session gets the monitor of a rebuild.
