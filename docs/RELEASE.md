# QuietProxy v0.1.0-beta.2

**In development. No release or tag has been published for this candidate.**

See the [changelog](../CHANGELOG.md). The panel still reports forwarding
policy only. A beta 1 user confirmed installation and panel access on
Debian ARM64 and Android but encountered a form submission error.
Real app forwarding and direct fallback remain unverified.

## Upgrade from beta 1

From the original checkout, run `git status --short`. Preserve any local
edits before switching revisions. Back up .env outside the checkout and
keep any local Compose overrides. If you edited compose.yaml directly,
compare it with the new file and move custom host bindings into .env or
compose.override.yaml. Do not overwrite local settings.

```sh
(umask 077; set -C; cat .env > ../quietproxy-beta1.env.backup)
```

Select **one** way to obtain the new source. With a local Git bundle
provided by the maintainer, place the bundle outside the checkout and run:

```sh
git fetch ../QuietProxy-beta2.bundle refs/heads/feature/beta2-usability-security
git switch --detach FETCH_HEAD
```

After the official tag is published, the alternative is:

```sh
git fetch origin tag v0.1.0-beta.2
git switch --detach v0.1.0-beta.2
```

Keep your current .env. In particular, leave ADMIN_IP, ADMIN_PORT,
PROXY_IP and the chat and media ports unchanged. The default username is
admin. Authentication stays enabled unless explicitly disabled.
Run the following from the same directory with the original Compose project
name. The new container starts paused and disconnects any existing sessions.

```sh
docker compose config --quiet
docker compose up -d --build
docker compose ps
```

Reload the panel in the browser to obtain a new form token. Check both
directions of the switch and confirm the API status matches. See
[network settings](NETWORK.md) and [device checks](HOMELAB.md).

To roll back, restore the original password configuration if needed, remove
any beta 2 TLS override, switch back with `git switch --detach v0.1.0-beta.1`
and run `docker compose up -d --build`. Beta 1 requires a password.

## Before publication

Run `./scripts/check.sh`, verify both auth modes, cross-origin rejection,
HTTP and HTTPS, and the [API](API.md). Repeat the Android form test on
the original LAN address with Firefox and check access through the VPN.
Record unresolved device limitations. Review the source, licenses and
artifacts before requesting publication approval.
