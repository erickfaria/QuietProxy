# Changelog

## v0.1.0-beta.2 (unreleased)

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
