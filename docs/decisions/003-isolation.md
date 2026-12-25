# 003 · Use a fresh, disconnected target

**Accepted.** A reused test database can hide missing objects or expose
sensitive data. A live database URL creates a risk of selecting the wrong
target. The CLI accepts only a local file and creates its own target.

Each instance uses an independent network namespace with networking
disabled, private tmpfs storage, random credentials and no published port.
Docker exec carries data over a local endpoint. The host can inspect and
remove a container by its recorded ID and random ownership label.

A named bridge would be useful for multiple application containers.
There is one database process here, so a bridge adds connectivity and
cleanup work. A VM offers a stronger isolation boundary at higher
provisioning cost. Use that boundary for higher-risk environments.
