# Security boundary

Use current Docker Engine (28 or later for loopback publishing isolation).
Keep administration on loopback, a trusted LAN or a restricted VPN.
HTTP Basic sends reusable credentials without encryption on plain HTTP.
Prefer HTTPS, SSH or an encrypted private VPN. Browsers may cache credentials.
Close private browsing sessions after use. Use a random password, protect
.env with mode 0600 and recreate the container after changing settings.
Docker administrators and rendered Compose configuration can see secrets.

Authentication is on by default. Only explicit `ADMIN_AUTH_ENABLED=false`
opens all administrative operations, including the API, to **any client
that can reach the listener**. Decide whether that includes other devices,
VPN peers, container networks or routes from outside the LAN. CSRF checks
do not authenticate clients or prevent DNS rebinding. Restrict network and
DNS access. Keep authentication enabled on shared networks.

On local HTTP, browsers may omit Sec-Fetch-Site. The previous no-referrer
policy could also turn a form POST's Origin into null. Go rejects that
combination before form validation. Beta 2 sets Referrer-Policy to same-origin
so same-origin POSTs can retain Origin without sending referrers to other
sites. Go still rejects cross-site Fetch Metadata and mismatched or null
origins in the fallback check. Without either header, the form token or
API control header remains mandatory. No permissive CORS or iframe embedding.

If a POST fails, reload the page after upgrades or restarts to obtain a fresh
token. Check whether browser privacy settings suppress Origin or a gateway
changes the original Host or port. Do not disable origin checks. The server
limits request size and time but has no brute-force throttling.

The relay has no client authentication. Anyone who can reach it can use the
two fixed routes or exhaust available sessions. Restrict reachability using
private network permissions. Check Docker port publishing and VPN routing
from a second device. Avoid wildcard host bindings and router port forwards.
Trust the host, DNS resolver and container network. No backend identity
verification is performed by the relay.

Report issues privately to the repository owner, using GitHub private
vulnerability reporting if enabled. Omit credentials and personal data.
