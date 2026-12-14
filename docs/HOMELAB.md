# Phone and Raspberry Pi trial

Use a spare device or consenting test accounts. Allow time for delayed
delivery. A paused panel alone cannot prove the app is offline.

## Prepare the host

1. On a 64-bit Raspberry Pi with Docker Engine and Compose v2, check
   `uname -m` reports `aarch64`. From the checkout run `git rev-parse --short HEAD`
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
   Configure the app with the Pi's reachable address, chat 5222 without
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
| Run `docker compose restart` while active | Reload the panel. Confirm it starts paused and can resume. |

If available, repeat on an isolated test network where the phone can reach
only the relay and the Pi can reach upstream. Compare with normal internet
access to distinguish proxy traffic from direct fallback. Leave routing
unconfirmed if you cannot isolate it. See [additional cases](ROADMAP.md).

Record only the revision, Pi model and OS, phone OS and app versions,
network type, outcomes and approximate recovery times. Omit addresses,
credentials, message content and identifiers. To finish, restore the phone's
previous proxy settings before running `docker compose down` on the host.
