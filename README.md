# QuietProxy

**Be connected on your own terms.**

This branch adds [named household profiles](docs/HOMELAB.md#profiles),
[compact widgets](docs/NETWORK.md#household-widget) and server-local schedules.
These additions are unreleased. Build this checkout with
`docker compose up -d --build` to try them. The rc.1 archive predates them.

[Português](docs/GUIA-PT-BR.md) · [Quick start](#quick-start) · [Upgrade from beta 2](docs/RELEASE.md#upgrade-from-beta-2) · [API](docs/API.md) · [Changelog](CHANGELOG.md)

I wanted to take a break from a few apps while keeping the rest of my phone
online. I built QuietProxy so I could set up a proxy once and choose when to
be reachable from a small web page.

QuietProxy is free, self-hosted software. One container runs the relay and a
mobile-friendly panel in English and Portuguese. There are no ads, accounts
with third parties, remote assets or telemetry.

> **[v1.0.0-rc.1](https://github.com/erickfaria/QuietProxy/releases/tag/v1.0.0-rc.1) is a test release.**
> Physical Raspberry Pi and Android checks are pending for this build.
> Keep your previous installation for [rollback](docs/RELEASE.md#roll-back).
> A manual choice now survives a restart.

Each profile has its own pair of TCP
ports. Pausing closes existing sessions for that pair and stops new traffic
through it. Other profiles and the panel stay available. Allowing connections
lets clients reconnect. Alerts, calls, linked devices and direct connections
may still work. QuietProxy reports only its own policy.

## How control works

A new profile starts paused. After a restart QuietProxy restores saved choices
before admitting traffic. Use **Allow connection** or **Pause connection** for
an indefinite decision, or pick a duration for a temporary one. Either action
replaces the previous override. **Return to automatic mode** cancels it.

Choose **Create profile** to give someone independent controls. Under
**Weekly schedule**, choose a date format and optionally an IANA time zone.
The default follows the server's local clock. Enter **allowed** hours, e.g. `09:00-12:00,14:00-18:00`.
Copy a day to another day, weekdays or the weekend. Edit text to change ranges
and clear it to remove them. A blank day adds no hours, `00:00-24:00` adds all
day and `22:00-02:00` carries into the next day, even if that day is blank.

Priority is manual override, unexpired temporary override, enabled schedule,
then profile default. **Saving a schedule does not cancel an override.**
The panel shows why connections are allowed or paused, the expiry and the
next effective change. [Time rules and API](docs/API.md).

## Quick start

Use Linux on AMD64 or ARM64 with Docker Engine and Compose v2.
[Install a release archive without Git](docs/RELEASE.md) or use a checkout
of the desired revision. The default branch may differ from this build.
Docker builds the application locally. The first build downloads the Go
builder image. You do not need to install Go on the host.

```sh
git clone --branch v1.0.0-rc.1 https://github.com/erickfaria/QuietProxy.git
cd QuietProxy
./scripts/setup.sh
docker compose ps
```

1. The installer creates a private `.env` file if one does not exist.
   In a private terminal, read the generated password with
   `sed -n 's/^ADMIN_PASSWORD=//p' .env`.
2. On the Docker host, open [the panel](http://127.0.0.1:9090/) and sign
   in as `admin`. On a headless server, use the
   [SSH tunnel instructions](docs/HOMELAB.md#prepare-the-host).
3. Select **Allow connection**, then **Pause connection**. Refresh if another tab
   changed the state. Bookmark your preferred language and theme.

To verify the default installation from the host, run this after pausing.
curl prompts for the password.

```sh
curl -fsS -u admin http://127.0.0.1:9090/api/v1/status
```

The expected response is `{"state":"paused"}`. To stop the service and remove
the container, run `docker compose down`. Your `.env` and named volume remain. Avoid `down -v`.

## Connect a phone

The default bindings only accept local access. To let a phone reach the relay
while keeping administration local, set `PROXY_IP` in `.env` to the server's
reachable private address. Run `docker compose up -d` and resume forwarding.

In a compatible app, enter that address, chat port **5222** with outer proxy
TLS disabled, and media port **7777**. Clients requiring the port 443 tunnel
are unsupported. Renaming the port does not add TLS. Follow the
[device trial](docs/HOMELAB.md) to check delivery, pauses and reconnection.

**Keep the relay private.** Anyone who can reach its ports can use the two
routes. Chat forwarding sends IP and port metadata to the upstream server.
Read [Privacy](docs/PRIVACY.md) and [Security](SECURITY.md) before changing
the network bindings.

## Configuration

Edit `.env` beside `compose.yaml`, then run `docker compose up -d`.
Recreating the container interrupts relay sessions. See [.env.example](.env.example).

| Setting | Default | Purpose |
| --- | --- | --- |
| `ADMIN_AUTH_ENABLED` | `true` | Protects the panel, API and health endpoint. |
| `ADMIN_USERNAME` | `admin` | Local Basic username without a colon. |
| `ADMIN_PASSWORD` | Generated by setup | Required with authentication. Use at least 24 random characters. |
| `ADMIN_IP` / `ADMIN_PORT` | `127.0.0.1` / `9090` | Web panel and API. |
| `PROXY_IP` | `127.0.0.1` | Published address for both relay ports. |
| `CHAT_PORT` / `MEDIA_PORT` | `5222` / `7777` | Host ports for chat and media. |
| `PROXY_HOST` | Panel host | Address shown to users for relay setup. Does not change network bindings. |
| `WIDGET_ORIGIN` | Empty | One exact HTTP(S) origin permitted to embed read-only widgets. |
| `EXTRA_PROFILES` | Empty | Additional id:chat:media triples. Publish each pair separately. |

Only set `ADMIN_AUTH_ENABLED=false` on a network you trust.
**Anyone who can reach the admin port can then control every profile.**
No password is needed in that mode. CSRF checks stay active. Plain HTTP
does not encrypt credentials. Prefer HTTPS, SSH or an encrypted private VPN.

The first profile is always `main`. See [profiles and local accounts](docs/HOMELAB.md#profiles)
to add more or grant access to selected profiles. Keep the server address
and ports unchanged when upgrading a single-profile setup.

## Guides

| Goal | Guide |
| --- | --- |
| Upgrade, verify or roll back | [Deployment and backup](docs/RELEASE.md) |
| Use LAN, VPN, local DNS, IPv6 or HTTPS | [Private networking](docs/NETWORK.md) |
| Show status on a home dashboard | [Homepage and other launchers](docs/NETWORK.md#homepage-and-other-launchers) |
| Check health or automate the switch | [HTTP API and curl examples](docs/API.md) |
| Diagnose login, connection or form errors | [Troubleshooting](docs/RELEASE.md#troubleshooting) |
| Understand the relay and upcoming work | [Architecture](docs/ARCHITECTURE.md) · [Roadmap](docs/ROADMAP.md) |

## Development

The Go application and tests live in `cmd/quietproxy/`. The panel is embedded
from `cmd/quietproxy/web/`. With Go 1.26, a C compiler for race tests and
Docker Compose, run `./scripts/check.sh` to check formatting, run vet and
race tests, build both Linux targets and validate Compose.

To run directly from source, stop any container using the same ports.
Use a shell with OpenSSL installed.

```sh
export ADMIN_PASSWORD="$(openssl rand -hex 32)"
go run ./cmd/quietproxy
```

Native builds store records under `DATA_DIR` (default `./data`). Use one writer per directory.
The native process reads environment variables. It does not load `.env`.
Use `ADMIN_ADDR`, `CHAT_ADDR` and `MEDIA_ADDR` for native bindings in
`host:port` or `[IPv6]:port` form. Defaults match the loopback ports above.

[Contributing](CONTRIBUTING.md) · [AGPL-3.0-only](LICENSE)
