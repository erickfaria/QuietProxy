# QuietProxy

**Be connected on your own terms.**

I wanted to take a break from a few apps without taking my whole phone
offline. I wanted to choose when to be reachable without changing my
settings every time I needed a break.

I started QuietProxy to make it easier to set up a proxy of my own.
The idea is simple. Configure a compatible app once, then pause or resume
its traffic from a small web page whenever you want a little time away.

QuietProxy is free, open-source software you can run at home. There are
no subscriptions, ads or tracking.

## What the switch does today

This prototype has one switch for two fixed routes, chat and media.
Pausing closes existing connections through the proxy and stops new ones.
Resuming lets apps reconnect. Other apps keep using their usual connections.

**Compatibility with real apps is still unverified.** Only traffic that
goes through QuietProxy is affected. Apps can connect directly, and you
may still receive notifications. There is no per-app selector.

## Try it locally

Use a Linux host with Docker Engine and Compose v2. From the repository root,
create a private configuration once (skip the first line if .env exists).

```sh
(umask 077; set -C; printf 'ADMIN_PASSWORD=%s\n' "$(openssl rand -hex 32)" > .env)
docker compose up -d
```

Open [the panel](http://127.0.0.1:9090/?lang=pt) and sign in as
`admin` with the value after `ADMIN_PASSWORD=` in .env. English and Portuguese
are available. Bookmark the URL in any dashboard without including credentials.
The first build needs the Go builder image. The final container runs offline
until clients use the enabled relay.

Forwarding starts **off on every restart**. Enable it to allow new sessions.
Stop it to close existing sessions on both routes. Refresh for changes made
in another tab. The panel stays up. Run `docker compose down` to remove
the container and network. Your .env remains on the host.

## Private network trial

By default all published ports use IPv4 loopback. For a phone, set
`PROXY_IP` in .env to the **host's** reachable private VPN IPv4 address
or a trusted LAN interface address. Keep the admin
port on loopback or set ADMIN_IP to a private encrypted VPN interface.
Reapply with `docker compose up -d`. See [security](SECURITY.md) before
changing addresses. No public port forwarding or DNS changes are required
if private routing and outbound access already work.

| Compose setting | Default | Purpose |
| --- | --- | --- |
| ADMIN_PASSWORD | required | Random secret, at least 24 characters |
| ADMIN_IP / ADMIN_PORT | 127.0.0.1 / 9090 | HTTP control |
| PROXY_IP / CHAT_PORT | 127.0.0.1 / 5222 | Chat TCP, no outer TLS |
| PROXY_IP / MEDIA_PORT | 127.0.0.1 / 7777 | Media TCP |

Use distinct host ports. In a compatible app’s proxy settings, try the
proxy IP, explicit chat port 5222 with proxy TLS off, and media port 7777. Save once.
If the client requires TLS or only accepts default port 443, this build
does not implement that mode. Do not map chat to 443. Test with a spare
device before relying on it. A port probe can complete a handshake even
when forwarding is off.

## Development

The Go application and its tests live in `cmd/quietproxy/`. The embedded
panel is in `cmd/quietproxy/web/`. See [alpha preparation](docs/RELEASE.md)
for the release checks in `scripts/check.sh`.

With Go 1.26 and a local compiler for race tests:

```sh
go test -race ./...
go vet ./...
export ADMIN_PASSWORD="$(openssl rand -hex 32)"
go run ./cmd/quietproxy
```

For login, use the password exported in your shell. Native runs accept ADMIN_ADDR, CHAT_ADDR and MEDIA_ADDR as
IPv4 host:port pairs, defaulting to the loopback endpoints above. Stop Compose
before using the same ports.

[Architecture and limitations](docs/ARCHITECTURE.md) · [Validation plan](docs/ROADMAP.md)
· [Privacy](docs/PRIVACY.md) · [Contributing](CONTRIBUTING.md)

Licensed under [AGPL-3.0-only](LICENSE).
