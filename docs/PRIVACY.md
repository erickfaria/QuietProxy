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

The local admin password lives in deployment configuration. A private local
volume holds profile IDs, names, default state, schedules, zones, overrides
and local usernames with grants and salted password hashes. Use aliases.
Removing a port mapping retains data. Delete retired records only while
stopped, after reviewing account grants and backups. No automatic uploads.
The ordinary export excludes accounts but can reveal routines.

CSRF secrets live in memory. The browser may retain Basic credentials, URLs
and local language and theme settings. The panel can temporarily remember
the open household view in the browser tab. The widget and profile API
show current connection counts and configured ports to authorized viewers.
No per-connection identity or count history is saved. Clear site data to remove preferences.
The panel sends referrer information only to the same origin. A dashboard
with access can observe authorized profile names and state changes. Its
retention policy is separate. No client list or traffic history is exposed.
