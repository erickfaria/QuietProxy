# QuietProxy development rules

Read README.md, docs/ARCHITECTURE.md, docs/PRIVACY.md and SECURITY.md first. Inspect
Git status, preserve existing edits and work on a feature branch. Never push,
merge, release or publish images without explicit authorization.

- Keep QuietProxy permanently free and open source, AGPL-3.0-only. Use only
  compatible open components and retain licenses and attribution.
- No telemetry, analytics, tracking, hidden collection, ads, monetization,
  paywalls, third-party accounts or commercial infrastructure dependencies.
  Fully self-hosted, local data and settings, private by default. No runtime
  outbound communication beyond necessary DNS and proxy forwarding.
- Write about choosing when to be available. Keep the public documentation
  and UI independent of app brands. Describe actual compatibility limits.
  Keep required destination names visible in the route definitions.
- No private APIs,
  account automation, credentials, message inspection, decryption, contact
  collection or communication history. Never add arbitrary destinations.
- Default to local authentication. Respect explicit administrator opt-out.
  Keep CSRF checks in both modes and the panel available while paused.
  Never require a proprietary administration service or an external account.
  Stop active sessions as well as new traffic. Never imply app connectivity.
- Prefer Go stdlib, embedded local assets, accessible mobile UI in English
  and Portuguese, one unprivileged container on ARM64 and AMD64. No remote
  assets, Docker socket, external schedulers, or unnecessary services.
  Keep future scheduling internal and persistent.
- Keep installation and maintenance simple for small home servers. Run
  gofmt, go vet ./..., go test -race ./... and verify affected deployments.
  Distinguish loopback tests from evidence on real devices.
