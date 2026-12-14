# Architecture decisions

## Transport reference

Reviewed WhatsApp/proxy at
[f48d4b1](https://github.com/WhatsApp/proxy/tree/f48d4b1271e01f61674d5e20980dd06d2e002857)
(README, FAQ, proxy/src/proxy_config.cfg and generate-certs.sh).
The MIT implementation by Meta Platforms, Inc. and affiliates uses HAProxy
in TCP mode. Its direct listeners are:

| Input | Destination | Behavior |
| --- | --- | --- |
| 80 | g.whatsapp.net:80 | PROXY v1 prefix |
| 443 | g.whatsapp.net:5222 | Terminate outer TLS, add PROXY v1 |
| 5222 | g.whatsapp.net:5222 | PROXY v1 prefix |
| 587, 7777 | whatsapp.net:443 | Opaque stream including media |

Upstream generates a private CA and server certificate for the outer tunnel.
Ports 8080, 8443 and 8222 expect an incoming PROXY header from a load
balancer. 8199 serves statistics. Static backend names use startup resolution
with health checks. The configuration uses 5 s connect and 200 s inactivity
timeouts. A persistent stream can outlive a listener pause.

## Decision for the prototype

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
EOF ends both directions (no half-close support). Limit: 64 shared sessions,
5 s dial, 200 s idle. SIGINT/SIGTERM drains HTTP for up to five seconds and
closes relay sessions. A crash or restart defaults to off. Only deployment
settings persist in .env. No schedule or database yet.

No UDP, call-specific handling or guarantee for voice/video, linked devices,
push notifications, automatic fallback, media, delivery or network changes.
The proprietary client and service can change independently.
