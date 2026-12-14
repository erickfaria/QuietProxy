# QuietProxy

> **v0.1.0-beta.2 · In development**
> For private testing. Real-device compatibility and direct fallback are still under evaluation.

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

This beta has one switch for two fixed routes, chat and media.
Pausing closes existing connections through the proxy and stops new ones.
Resuming lets apps reconnect. Other apps keep using their usual connections.

**Compatibility with real apps is still unverified.** Only traffic that
goes through QuietProxy is affected. Apps can connect directly, and you
may still receive notifications. There is no per-app selector.

## Try it locally

On Linux with Docker Engine and Compose v2 running, open a terminal
in the project directory and run:

```sh
./scripts/setup.sh
```

The script creates a private .env file with a random password on first
use. It builds and starts the container and prints the panel address.
Running it again keeps your settings and rebuilds the app. A container
recreation closes active sessions and starts paused.

Open [the panel](http://127.0.0.1:9090/?lang=pt) on the host. Sign in
as `admin` with the value after `ADMIN_PASSWORD=` in .env. To see the
generated password in a private terminal, run `sed -n 's/^ADMIN_PASSWORD=//p' .env`.
Keep the password out of screenshots and bookmarks.

Choose English or Portuguese and a light, dark or system theme.
Bookmark the resulting URL to keep your preferences without cookies.
Once .env exists, `docker compose up -d` also works without the script.

The first build needs the Go builder image. The final container runs offline
until clients use the enabled relay.

Forwarding starts **off on every restart**. Enable it to allow new sessions.
Stop it to close existing sessions on both routes. Refresh for changes made
in another tab. The panel stays up. Run `docker compose down` to remove
the container and network. Your .env remains on the host.

## Administration

Authentication defaults to on. Existing beta 1 credentials continue to
work. To use a different login, set `ADMIN_USERNAME` in .env. To open
the panel and API without a login on a trusted network, set:

```dotenv
ADMIN_AUTH_ENABLED=false
```

No password is required in that mode. **Anyone who can reach the panel
can control the proxy.** Form and API origin protections remain in force.
Run `docker compose up -d` after editing .env. To restore authentication,
set the flag to true and provide a random password of at least 24 characters.
Invalid settings stop startup. Check `docker compose logs quietproxy` if
the container restarts. See [.env.example](.env.example).

- [Upgrade from beta 1](docs/RELEASE.md#upgrade-from-beta-1)
- [LAN, VPN, HTTPS and Homepage](docs/NETWORK.md)
- [Local control API and curl examples](docs/API.md)

## Private network trial

Follow the [phone and Raspberry Pi trial](docs/HOMELAB.md) for step-by-step checks.

By default all published ports use IPv4 loopback. For a phone, set
`PROXY_IP` in .env to the **host's** reachable private VPN address
or a trusted LAN interface address. Keep the admin
port on loopback or set ADMIN_IP to a private encrypted VPN interface.
Reapply with `docker compose up -d`. See [security](SECURITY.md) before
changing addresses. No public port forwarding or DNS changes are required
if private routing and outbound access already work.

| Compose setting | Default | Purpose |
| --- | --- | --- |
| ADMIN_AUTH_ENABLED | true | Set exactly false to disable login |
| ADMIN_USERNAME | admin | Basic username without a colon |
| ADMIN_PASSWORD | required with auth | Random secret, at least 24 characters |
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
panel is in `cmd/quietproxy/web/`. See [beta release notes](docs/RELEASE.md)
for the release checks in `scripts/check.sh`.

With Go 1.26 and a local compiler for race tests:

```sh
go test -race ./...
go vet ./...
export ADMIN_PASSWORD="$(openssl rand -hex 32)"
go run ./cmd/quietproxy
```

For login, use the password exported in your shell. Native runs accept ADMIN_ADDR, CHAT_ADDR and MEDIA_ADDR as
IPv4 or bracketed IPv6 host:port pairs, defaulting to the loopback endpoints above. Stop Compose
before using the same ports.

[Architecture and limitations](docs/ARCHITECTURE.md) · [Validation plan](docs/ROADMAP.md)
· [Privacy](docs/PRIVACY.md) · [Contributing](CONTRIBUTING.md)

Licensed under [AGPL-3.0-only](LICENSE).
