# Install, upgrade and recover

[Português](GUIA-PT-BR.md) · [Network setup](NETWORK.md) · [Changes](../CHANGELOG.md)

## Release archive without Git

**v1.0.0-rc.2 is a test release.** Keep your previous directory for rollback.
The host needs curl, tar, Docker and Compose v2.
Use a new directory and stop if any command fails. Keep the previous
deployment intact.

```sh
(
  set -euC
  umask 077
  mkdir quietproxy-rc2
  cd quietproxy-rc2
  curl -fL https://github.com/erickfaria/QuietProxy/archive/refs/tags/v1.0.0-rc.2.tar.gz > source.tar.gz
  tar -xzf source.tar.gz --strip-components=1
)
```

For a **new** installation, enter that directory and run `./scripts/setup.sh`.
Alternatively create a private .env using [.env.example](../.env.example),
set a random administrator password of at least 24 characters, then run
`docker compose up -d --build`. The first build downloads a pinned Go builder.
No image registry, account or update check is needed at runtime.
[Connect your device](HOMELAB.md#prepare-the-host).

## Upgrade from rc.1

1. Before changing versions, take a [local backup](#local-backup-and-migration)
   with `export --include-accounts`. Protect the password hashes and save
   your private deployment files separately.
2. Follow steps 1 and 2 below to deploy rc.2 with the original project
   name and volume. Ensure the Docker host has `/etc/localtime` for the
   read-only time zone mount. Reopen the panel and check each schedule.
   Configured schedules retain their zone. Empty, disabled schedules with
   the old UTC default now follow the host clock.
3. To roll back to rc.1, stop rc.2, use the previous source and restore
   the pre-upgrade archive into an empty volume under a fresh project name.
   The rc.1 reader rejects new fields. Keep the rc.2 volume intact.

## Upgrade from beta 2

1. In the old directory, run `docker compose ls` and record the project name.
   Keep the directory, .env, private overrides, keys and any custom mounts.
   If you edited compose.yaml directly, merge your changes into a private
   override for the new version. Keep the new data mount. Review relative
   paths, symlinks, COMPOSE_FILE and any custom project name.
2. Extract the archive in a new sibling directory as above. From the **old**
   directory, copy private deployment files without replacing existing files.
   Use the same project name for every command, including future maintenance.
   Replace `quietproxy` below if needed. Check the new port bindings before
   starting. Avoid sharing rendered Compose output containing secrets.

```sh
(
  set -euC
  umask 077
  cat .env > ../quietproxy-rc2/.env
  if [ -f compose.override.yaml ]; then
    cat compose.override.yaml > ../quietproxy-rc2/compose.override.yaml
  fi
)
cd ../quietproxy-rc2
export COMPOSE_PROJECT_NAME=quietproxy
docker compose config --quiet
docker compose build
docker compose up -d
docker compose ps
```

3. Reopen the usual address to refresh the form token. Check `/profiles/main`
   and [API status](API.md). The first v1 start on an empty volume is paused.
   Allow connections when ready. No client edits are needed. Beta 2 stored
   no switch state. Later v1 starts restore policy from the project volume
   `quietproxy-data`. Container replacement closes current connections.
   Preserve the project name across shell sessions, e.g. in .env.

## Local backup and migration

Keep .env, private overrides, keys and the exact source version separately.
They contain credentials and determine the port mappings. Protect backups
with restrictive permissions and encrypted local storage. From the running
deployment directory, stop the service to take a consistent snapshot.

```sh
docker compose stop quietproxy
(umask 077; set -C; docker compose run --rm --no-deps -T quietproxy export > ../profiles.json)
docker compose start quietproxy
```

Check the export command succeeded before relying on the file. Use a fresh
filename each time. The default contains all profile records, including
retired IDs. For full migration use `export --include-accounts` instead of
`export`. **That adds usernames, grants and password hashes.** No archive
includes the admin password, .env or browser preferences.

On the destination, restore private files, review addresses and build the
same revision. Before the first start, in an **empty** project volume run

```sh
docker compose build
docker compose run --rm --no-deps -T quietproxy restore < ../profiles.json
docker compose up -d
```

Proceed only after a successful restore. The command validates all records
before writing. It refuses a nonempty volume. For recovery on the same host
stop the old project and use a fresh project name for all three commands.
If interrupted, keep the partial volume for inspection and retry in a fresh
one. Never share a data directory between running instances. Confirm
permissions, profile IDs, deadlines and account grants after restoration.

## Roll back

Stop v1 and keep its volume. Return to the untouched beta 2 directory,
use the original Compose project name and run `docker compose up -d --build`.
Beta 2 starts paused and ignores v1 storage. It has only the original profile
and administrator. Restore client ports if you moved them. Keep v1 archives
for v1. Do not import a newer schema into an older binary or run `down -v`.

## Image distribution

Build locally on either ARM64 or AMD64. To move an image without a registry,
use `docker image save` and `docker image load` for matching architectures
and the same Compose image name, then `docker compose up -d --no-build`.
Publishing versioned multi-platform images would require separate build,
provenance and maintenance work. No published image is assumed.

## Troubleshooting

| Symptom | Check |
| --- | --- |
| Container keeps restarting | Run `docker compose logs --tail=50 quietproxy`. Verify the password length, username and auth flag. If using TLS, check both certificate paths and permissions. |
| Phone cannot reach the panel | A phone's loopback address points to the phone. Check the host's `ADMIN_IP`, published port and private route. See [network examples](NETWORK.md). |
| Login returns 401 | Check `ADMIN_USERNAME` and `ADMIN_PASSWORD`. Clear cached Basic credentials or try a private window. |
| Panel returns 403 | Reload after a restart. Check that the browser uses one origin and that a gateway preserves the Host and port. See [CSRF behavior](../SECURITY.md). |
| API POST returns 403 | Include `X-QuietProxy-Control: 1`. Cross-origin browser scripts cannot control the relay. |
| Status is paused but messages arrive | Test for direct connections and linked devices. Use the [device checklist](HOMELAB.md). A successful TCP handshake alone does not prove forwarding. |
| Profile shows a data error | Check disk space, volume permissions for UID 65532 and logs. Preserve the original volume and restore a verified backup into a fresh one. |
| Schedule seems ignored | Check the reason, profile time zone, host clock and overnight ranges. Cancel any manual or temporary override. |
| Extra ports unavailable | Verify both EXTRA_PROFILES and the host port mappings, then recreate the container. |

## Verification

Run `./scripts/check.sh` from source with Go 1.26, a C compiler and
Docker Compose. Automated tests exercise local HTTP and TCP peers, isolated
accounts, simulated clock changes, data recovery and templates. Cross-building
and emulation do not validate actual devices. See [field results](HOMELAB.md#reported-beta-2-results)
and [remaining checks](ROADMAP.md).

For rc.1, the Go tests passed on AMD64 and under ARM64 emulation.
The race detector ran on AMD64. Both Linux targets compiled. Local Compose
checks covered login on and off, a scoped account, restart, offline restore
to a fresh volume and a beta 2 → rc.1 → beta 2 → rc.1 migration with private
settings preserved. Real phone and Raspberry Pi results still refer to beta 2.


For rc.2, the Go suite passed on AMD64 and emulated ARM64, with race
checks on AMD64. Local tests covered profile creation, restart, the host
clock in Docker and iframe restrictions in Chromium. Physical devices and
a live Homepage installation remain unverified.
