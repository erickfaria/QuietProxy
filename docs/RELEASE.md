# QuietProxy v0.1.0-beta.1

**Beta · In development**

## Release notes

QuietProxy gives you a single switch for pausing and resuming two fixed TCP
routes from a private web panel. The panel supports English and Portuguese with light, dark and system themes.
Stopping closes active sessions and leaves the panel available. Each restart
starts paused. Installation requires a local admin password.

The switch only affects traffic routed through the proxy. Direct fallback,
notifications and calls may still work. No per-app selection, schedules or
timed pauses are included. Read the [security guidance](../SECURITY.md)
before connecting another device.

Automated tests passed on AMD64 and under ARM64 emulation. Testing on a
physical Raspberry Pi and phone is pending. Use the [homelab guide](HOMELAB.md)
to check reconnection and direct fallback before relying on a pause.

For Docker Compose, download the source archive, extract it and run
`./scripts/setup.sh` from its root. The optional Linux binary archives
contain a standalone executable. Set ADMIN_PASSWORD to a private random
value of at least 24 characters and run `./quietproxy` for loopback access.

## Verification steps

Run from a clean checkout with Go 1.26, a C compiler and Docker Compose v2.

1. Run `./scripts/check.sh` for formatting, vet, race tests, both Linux
   builds and Compose validation. Cross-compilation alone cannot validate
   runtime behavior.
2. Follow the [installation steps](../README.md#try-it-locally) in an
   isolated test environment. Run `docker compose up -d --build` to test
   the current checkout. Check unauthenticated access returns 401, log in,
   switch languages, resume, pause and resume again.
3. Run `docker compose restart`, refresh and check forwarding is off.
   Repeat on an ARM64 home server. Check reachability from the intended
   private network only. Finish with `docker compose down`.
4. Complete the [device trials](HOMELAB.md). Record the commit, platform,
   client version, network type and outcomes without personal data.
   Verify both routes, interruption of existing sessions, recovery and
   direct fallback before recommending this build.
5. Review known limitations, licenses and corresponding source for the
   exact revision. Publish only with explicit approval.
