# Privacy

QuietProxy stores no traffic history. It forwards opaque bytes in memory,
without parsing conversations, terminating TLS or asking for a WhatsApp
account. No analytics, trackers, ads, remote assets or background probes.
Technical startup and server errors can appear in local container logs.
Protect those logs and limit retention on the host.

For chat, the PROXY v1 header sends the peer and local IPv4 addresses and
ports seen by the listener to WhatsApp. These can include private addresses
or NAT-translated values. Media gets no such header. The resolver sees
destination lookups and the service sees the relay's outbound address.
This does not provide anonymity. Other apps, linked devices and WhatsApp
itself may communicate outside the relay.

The local admin password lives in deployment configuration. The switch
and CSRF token live in process memory. No browser storage is required
beyond the browser's own HTTP authentication behavior.
