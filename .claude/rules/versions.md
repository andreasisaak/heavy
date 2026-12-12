---
paths:
  - "internal/lists/**"
  - "internal/protocol/**"
  - "internal/sessions/**"
  - "internal/history/**"
  - "internal/slots/**"
  - "internal/client/**"
  - "internal/daemon/**"
---

# Versions side by side

- Several versions of heavy run on one machine, since sessions keep the hooks they started with. One daemon serves them all.
- Read a new shared format past what a version does not know.
- Send a new protocol field only to a heavy that knows it, since older versions read the protocol strictly.
- The daemon owns the queue. Other code reads it through the protocol.
