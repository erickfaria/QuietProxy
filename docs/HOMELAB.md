# Profiles and device testing

## Profiles

On this development build, choose **Create profile**, enter a unique name
(up to 80 bytes) and submit. Administrators and trusted open-mode visitors
can create profiles. A new profile starts paused. **Connection details**
shows the host and ports. Set PROXY_HOST to the address reachable by
phones if the default panel hostname is unsuitable. Use the same host
and change only the pair of ports on each phone.

QuietProxy tries home2 (5223 and 7778), home3 (5224 and 7779) and so on,
skipping unavailable pairs. Names can change without changing the ID.
**Docker users** must merge the displayed ports into compose.override.yaml
and run `docker compose up -d` unless the selected pair is already published.
Keep the host and internal port numbers identical for additional profiles.
Do not add UI-created IDs to EXTRA_PROFILES. Native listeners start
immediately. Back up the data volume and port mappings together.

**Household profiles** lists only permitted profiles. Open TCP connections
count current upstream streams. One client can open several. A client can
also be idle, using another connection or reconnecting. This display cannot
establish a person's presence.

## Preconfigured profiles

`main` always uses the original chat and media mappings. To add a profile,
set `EXTRA_PROFILES=work:5223:7778` in .env. For multiple profiles use
comma-separated entries, e.g. `work:5223:7778,maria:5224:7779`.
Use unique IDs of up to 32 characters starting with a lowercase letter,
followed by lowercase letters, digits, underscores or hyphens. Up to 31
extra profiles. Each internal port must be unique, including 9090, 5222
and 7777 reserved by the default Compose service.

Merge these entries into `compose.override.yaml` for work, adding a pair
for each additional profile you want reachable. Avoid host port collisions.

```yaml
services:
  quietproxy:
    ports:
      - "${PROXY_IP:-127.0.0.1}:5223:5223"
      - "${PROXY_IP:-127.0.0.1}:7778:7778"
```

Run `docker compose config --quiet` and `docker compose up -d`. Adding
ports recreates the container and interrupts all profiles briefly. Changing
policy in the UI never requires recreation. Use the new **host** ports in
the second app. Test both clients at once. Pausing one must leave the other
connected. For preconfigured profiles, removing the mappings and entry retires a profile but retains
its files and grants. Never reuse IDs for another person without review.

## Local accounts

The administrator in .env controls all profiles. With authentication enabled,
use Bash in a private terminal on the host to grant selected profiles.
Use a random password of at least 16 bytes. Repeating set replaces **both**
the password and the complete list. Append more IDs separated by spaces.

```bash
read -rs -p 'New local password ' secret
printf '%s\n' "$secret" | docker compose exec -T quietproxy /quietproxy account set alex work
unset secret
```

Open `/profiles/work` in a private window as alex. Test that `/profiles/main`
is inaccessible. Revoke with `docker compose exec -T quietproxy /quietproxy account delete alex`.
Account names follow the same syntax as profile IDs and must differ from
the administrator name. Trusted open mode skips all grants and allows every
visitor to manage every profile. Anyone with access to relay ports can
use them independently of web permissions.

## Reported beta 2 results

The operator reported successful installation on a Debian ARM64 Raspberry Pi
with 4 GB RAM using one Compose container, Firefox on Android, a private VPN
and Homepage. In the Android messaging client, pausing and resuming communication
worked. The panel remained reachable during pauses and direct access without
login worked. This is a user report for v0.1.0-beta.2. Automated tests use
synthetic TCP peers. Neither establishes v1 mobile compatibility.

## Device checklist
Use a spare device or consenting test accounts. Allow time for delayed
delivery. A paused panel alone cannot prove the app is offline.

## Prepare the host

1. On a 64-bit Raspberry Pi with Docker Engine and Compose v2, check
   `uname -m` reports `aarch64`. Record the archive version or commit
   and `./scripts/setup.sh`. Check `docker compose ps` shows a running service.
2. Keep the panel on loopback. From a trusted computer with SSH access
   to the Pi, run `ssh -N -L 19090:127.0.0.1:9090 user@pi`, substituting
   your SSH destination. While the tunnel is open, use
   [the panel](http://127.0.0.1:19090/?lang=pt) on that computer. Use
   the configured credentials (default username `admin`) if login is enabled.
3. In .env on the Pi, add `PROXY_IP=192.168.1.50`, substituting the Pi's
   actual private VPN or trusted LAN address. Run `docker compose up -d`
   and refresh the panel. The relay accepts anyone who can reach it.
   Do not forward public ports. For phone access to the panel itself, use
   a restricted encrypted VPN and bind ADMIN_IP only to its private address.
4. Verify normal delivery without the proxy first. Enable forwarding.
   On Android open Settings → Storage and data → Proxy → Set up proxy. Enter the Pi's reachable address, chat 5222 without
   outer proxy TLS and media 7777. If the app requires a different protocol,
   record that limitation and stop.

## Run three pause cycles

| Action | What to check |
| --- | --- |
| Resume | Exchange a test message and small file in both directions. |
| Pause during a transfer | Note if the transfer stops. Keep the panel accessible. |
| Wait two minutes | Try another message in each direction. Record actual delivery separately from notifications. |
| Resume without editing the app | Record time to reconnect, pending deliveries, duplicates and file recovery. |
| Switch networks while paused | Check whether losing the route to the Pi causes direct fallback. Restore the original network. |
| Run `docker compose restart` while active | Reload the panel. Confirm the current policy returns and expired exceptions stay cleared. |

If available, repeat on an isolated test network where the phone can reach
only the relay and the Pi can reach upstream. Compare with normal internet
access to distinguish proxy traffic from direct fallback. Leave routing
unconfirmed if you cannot isolate it. See [additional cases](ROADMAP.md).

Record only the revision, Pi model and OS, phone OS and app versions,
network type, outcomes and approximate recovery times. Omit addresses,
credentials, message content and identifiers. To finish, restore the phone's
previous proxy settings before running `docker compose down` on the host.
