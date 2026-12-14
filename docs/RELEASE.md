# Beta 2 deployment

[Back to QuietProxy](../README.md) · [Changes](../CHANGELOG.md) · [Português](GUIA-PT-BR.md)

This guide tracks `v0.1.0-beta.2` on `main`. The commands
below use the current branch tip. Record its commit if you need to reproduce
a test. They also work from a detached checkout of the beta 1 tag.

## Upgrade from beta 1

Run commands in the **original checkout** with the same Compose project name.
Check for local edits first. If you customized `compose.yaml`, save your edits
and move the relevant settings to `.env` or a private `compose.override.yaml`
before proceeding. Never commit credentials.

```sh
git status --short
git rev-parse --short HEAD
(umask 077; set -C; cat .env > ../quietproxy-beta1.env.backup)
```

Confirm the backup succeeded. If that filename already exists, use another
name. Save local overrides separately. The upgrade keeps the existing
username default, password, addresses and ports from `.env`. No database
migration is needed. The service starts paused when recreated.

```sh
git fetch origin main
git switch --detach FETCH_HEAD
git rev-parse --short HEAD
docker compose config --quiet
docker compose up -d --build
docker compose ps
```

Reload the panel at your usual URL so the browser receives a fresh form
token. Check that it starts paused. Resume, pause and compare the panel with
[GET /api/v1/status](API.md). If you changed authentication, use the new
credentials or omit Basic authentication in open mode.

## Roll back

Restore the original `.env` from your backup if you changed it. Beta 1
requires a password and uses the username `admin`. Remove beta 2 TLS
settings and use a secure tunnel if you previously relied on native HTTPS.
Preserve any other private overrides.

```sh
git fetch origin tag v0.1.0-beta.1
git switch --detach v0.1.0-beta.1
docker compose up -d --build
docker compose ps
```

## Troubleshooting

| Symptom | Check |
| --- | --- |
| Container keeps restarting | Run `docker compose logs --tail=50 quietproxy`. Verify the password length, username and auth flag. If using TLS, check both certificate paths and permissions. |
| Phone cannot reach the panel | A phone's loopback address points to the phone. Check the host's `ADMIN_IP`, published port and private route. See [network examples](NETWORK.md). |
| Login returns 401 | Check `ADMIN_USERNAME` and `ADMIN_PASSWORD`. Clear cached Basic credentials or try a private window. |
| Panel returns 403 | Reload after a restart. Check that the browser uses one origin and that a gateway preserves the Host and port. See [CSRF behavior](../SECURITY.md). |
| API POST returns 403 | Include `X-QuietProxy-Control: 1`. Cross-origin browser scripts cannot control the relay. |
| Status is paused but messages arrive | Test for direct connections and linked devices. Use the [device checklist](HOMELAB.md). A successful TCP handshake alone does not prove forwarding. |

## Validation scope

Beta 1 was installed on Debian ARM64 with Android panel access. Beta 2
has automated tests for local HTTP origins, both authentication modes,
API controls and TCP reconnection. Repeat the form test in Firefox on
Android, the [dashboard integration](NETWORK.md#homepage-and-other-launchers)
and the [device trial](HOMELAB.md) on the target hardware before relying on it.
