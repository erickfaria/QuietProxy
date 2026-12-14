# Privacy

QuietProxy stores no traffic history. It forwards opaque bytes in memory,
without parsing conversations, terminating relay TLS or requesting app credentials. No analytics, trackers, ads, remote assets or background probes.
Technical startup and server errors can appear in local container logs.
Protect those logs and limit retention on the host.

For chat, the PROXY v1 header sends the peer and local IP addresses and
ports seen by the listener to the chat server. These can include private addresses
or NAT-translated values. Media gets no such header. The resolver sees
destination lookups and the service sees the relay's outbound address.
This does not provide anonymity. Apps and linked devices may communicate outside the relay.

The optional local admin password lives in deployment configuration. The switch
and CSRF token live in process memory. No browser storage is required
beyond the browser's own HTTP authentication behavior.

The API reports no client identities or session counts. The panel sends
referrer information only on same-origin requests. A dashboard configured
to poll status can observe state changes. Its credentials and data retention
are managed separately by the operator.
