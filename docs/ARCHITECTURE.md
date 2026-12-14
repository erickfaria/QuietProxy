# Architecture decisions

## Transport reference

The reference TCP proxy reviewed for this prototype (MIT, revision
`f48d4b1271e01f61674d5e20980dd06d2e002857`) uses HAProxy. Its direct
listeners are:

| Input | Destination | Behavior |
| --- | --- | --- |
| 80 | Chat port 80 | PROXY v1 prefix |
| 443 | Chat port 5222 | Terminate outer TLS, add PROXY v1 |
| 5222 | Chat port 5222 | PROXY v1 prefix |
| 587, 7777 | Media port 443 | Opaque stream including media |

The two active destination hostnames are defined in `cmd/quietproxy/service.go`. Review
them before enabling forwarding. Clients cannot choose a destination.

Upstream generates a private CA and server certificate for the outer tunnel.
Ports 8080, 8443 and 8222 expect an incoming PROXY header from a load
balancer. 8199 serves statistics. Static backend names use startup resolution
with health checks. The configuration uses 5 s connect and 200 s inactivity
timeouts. A persistent stream can outlive a listener pause.

## Forwarding

Implement only 5222 and 7777 using Go's standard library. This avoids key
management and TLS termination while testing explicit ports. Upstream
recommends 443 and 587, so device testing is essential. Resolve fixed names
through the system resolver on each IPv4 dial. No probes, destination input,
incoming PROXY header parsing, or public statistics. A failed dial closes
that stream. The switch reports admission policy, never backend health.

HAProxy could pause frontends and terminate existing backend sessions through
its privileged local Runtime API. That requires coordinating multiple commands,
handling partial transitions and supervising a second process. Reconsider it
if TLS compatibility or load requires it. The current single process shares
a failure domain but the HTTP listener runs independently of relay state.

A mutex serializes changes and admission. Off cancels pending dials, closes
both sockets of each active pair and waits for both copy loops before returning.
Newly accepted sockets while off are closed. Bytes already sent cannot be
recalled. Re-enabling creates a new context; clients must reconnect. Either
EOF ends both directions (no half-close support). Limit: 64 sessions per profile,
5 s dial, 200 s idle. SIGINT/SIGTERM drains HTTP for up to five seconds and
closes relay sessions. At startup the process binds all restored pairs before serving. Conflicting
bindings abort startup. Creating a profile reserves both sockets under a
registry lock, writes the paused profile and then starts its listeners.
It never changes Docker port publishing. Per-gate atomic counters track
established upstream streams without identifying clients.

No UDP, call-specific handling or guarantee for voice/video, linked devices,
push notifications, automatic fallback, media, delivery or network changes.
The proprietary client and service can change independently.

## Local policy

Each configured pair gets its own gate. A profile mutex serializes edits,
clock ticks and snapshots. The Linux Compose service mounts the host's /etc/localtime read-only.
The server uses Go's Local location unless the schedule specifies an IANA
override. Recreate the container if the host replaces its time zone file.
A one-second ticker reads wall time anew to handle
clock changes. Before any relay accepts traffic, the same evaluator discards
expired exceptions and applies current policy. An in-memory weekly minute
table uses embedded IANA rules. Next changes are computed on demand over
up to 15 days, including a week with a skipped local interval.

One versioned JSON record per profile or local account keeps writes small,
isolates profile faults and avoids a database dependency. Files are written
with mode 0600, synced, renamed on the same filesystem and followed by a
directory sync. A SHA-256 checksum covers each payload. Use a local volume
with POSIX semantics, one instance and offline backups. No multi-file
transaction is promised. Invalid profile data or a failed write locks that
profile paused until restart and recovery. Missing records start paused.
The deployment owns port mappings so the service needs no Docker socket.

## Administration

The panel, JSON API and health endpoint use one HTTP listener, with optional
native TLS. All requests share one authentication policy. Writes pass Go's
CrossOriginProtection before dispatch. Forms additionally require a profile-specific
HMAC token in the body. API actions require a custom header.
No GET handler mutates forwarding. The panel and API call the same profile controller.

IPv4 and IPv6 clients can use native TCP listeners. The chat route writes
PROXY v1 TCP4 or TCP6 according to the incoming socket. Container port
translation can change the address family seen by the listener. Upstream
dials remain IPv4. No client-provided forwarding metadata is trusted.
