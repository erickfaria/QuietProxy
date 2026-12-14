# Changelog

## v1.0.0-rc.2 (2026-12-14)

- Create named household profiles from the panel. See each relay address,
  port pair, policy and current TCP count. Additional Docker ports require
  explicit publishing.
- Follow server time for new and untouched schedules, retain configured
  schedules and choose one of four date formats.
- Show a cut cable during pauses and provide read-only household and
  single-profile widgets with optional origin-restricted embedding.

## v1.0.0-rc.1 (2026-12-14)

First release candidate for testing. Physical device validation is pending.

- Added independent profile port pairs, scoped local accounts, stable
  bookmarks and profile API operations. The beta API still controls main.
- Added weekly allowed intervals, IANA zones, permanent and timed controls,
  automatic return and a bilingual schedule editor.
- Added private local storage, record integrity checks and offline export
  and restore. **Restarts now restore policy.** A fresh volume starts paused.
- Kept the original relay protocol and host ports. See the
  [upgrade and rollback guide](docs/RELEASE.md#upgrade-from-beta-2).

## v0.1.0-beta.2

- Fixed local HTTP form submission when the browser omits Fetch Metadata
  and the previous referrer policy would suppress the origin.
- Added configurable local username and explicit login opt-out. Existing
  installations keep authentication enabled without editing .env.
- Added authenticated-by-default JSON status, pause, resume and health
  routes. Documented private network bindings and dashboard integration.
- Added native IPv6 listeners and optional TLS on the admin port.
- Kept the panel layout, translations, themes and paused startup behavior.

## v0.1.0-beta.1

- Introduced the two-route TCP relay, manual control, bilingual panel
  with three themes, Docker Compose installer and initial device test plan.
