# Security boundary

Experimental single-admin service. Use current Docker Engine (28 or later
for loopback publishing isolation). Keep the panel local or on an encrypted
private VPN restricted to the operator. HTTP Basic sends a reusable secret
without transport encryption. Never expose it to a public or shared LAN.
Browsers may cache credentials. Close the private browsing session after use.
Use a random password, protect .env with mode 0600 and rotate by editing it
and recreating the container. Docker administrators and rendered Compose
configuration can see environment secrets.

POST changes require authentication, a per-process random form token and
Go's cross-origin checks. The server limits request size and time. It has
no brute-force throttling. Avoid untrusted clients on all listeners.

The relay has no client authentication. Anyone who can reach it can use the
two fixed routes or exhaust available sessions. Restrict reachability using
private network permissions. Check Docker port publishing and VPN routing
from a second device. Avoid wildcard host bindings and router port forwards.
Trust the host, DNS resolver and container network. No backend identity
verification is performed by the relay.

Report issues privately to the repository owner, using GitHub private
vulnerability reporting if enabled. Omit credentials and personal data.
