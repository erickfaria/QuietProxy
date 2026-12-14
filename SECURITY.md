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
combination before form validation. QuietProxy sets Referrer-Policy to same-origin
so same-origin POSTs can retain Origin without sending referrers to other
sites. Go still rejects cross-site Fetch Metadata and mismatched or null
origins in the fallback check. Without either header, the form token or
API control header remains mandatory. No permissive CORS. The control panel always forbids framing. Only GET
on /widget and /widget/{id} can opt into framing by a single trusted origin.
The widget has no forms or control tokens. Keep WIDGET_ORIGIN empty when unused.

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

## Accounts and isolation

Basic authentication is checked on every request. There are no server sessions
or logout cookies. Use separate browser profiles on shared devices. Changing
a grant affects subsequent requests and does not undo actions already applied.
Local users can change every policy of their assigned profiles. With authentication enabled, only the administrator can create new
profiles and listeners. Open mode grants creation to every visitor. Only
host operators can provision accounts or publish additional Docker ports. Forms carry a token bound to
the profile, username and process. Account checks use PBKDF2-HMAC-SHA256
(600,000 iterations, independent random salts) with two simultaneous checks.
A busy server can return 503. Do not expose it to untrusted clients.

**Port separation is not client authentication.** Someone who can reach a
different pair can use its forwarding policy. Restrict access to specific
ports at the network boundary when that matters. Never recycle a profile ID
without reviewing stored policy and account grants. Removing a listener does
not erase either. Protect the volume and exports as secrets. Record checksums
detect accidental changes but cannot defend against a malicious host.

Report issues privately to the repository owner, using GitHub private
vulnerability reporting if enabled. Omit credentials and personal data.
