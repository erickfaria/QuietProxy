# First alpha preparation

Proposed version: `v0.1.0-alpha.1`. Unreleased.

## Draft notes

QuietProxy gives you a single switch for pausing and resuming two fixed TCP
routes from a private web panel. The panel supports English and Portuguese with light, dark and system themes.
Stopping closes active sessions and leaves the panel available. Each restart
starts paused. Installation requires a local admin password.

The switch only affects traffic routed through the proxy. Direct fallback,
notifications and calls may still work. No per-app selection, schedules or
timed pauses are included. Read the [security guidance](../SECURITY.md)
before connecting another device.

## Candidate checks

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
   exact revision. Publication requires separate approval.
