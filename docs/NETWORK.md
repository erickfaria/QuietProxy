# Private access and dashboards

All examples use private addresses. Substitute addresses assigned to your
host. Bind only the interfaces you need. A private IP alone does not restrict
which routed clients may connect. Keep public port forwarding off.

## LAN or VPN

For a trusted LAN, edit .env and run `docker compose up -d`. This example
keeps the default authentication setting. HTTP does not encrypt credentials.

```dotenv
ADMIN_IP=192.168.1.93
ADMIN_PORT=8095
PROXY_IP=192.168.1.93
```

| Network | Host IP for ADMIN_IP or PROXY_IP | Panel example |
| --- | --- | --- |
| LAN | 192.168.1.93 | http://192.168.1.93:8095/ |
| Local DNS | 192.168.1.93 | http://quiet.home.arpa:8095/ |
| Tailscale with MagicDNS | 100.90.80.70 | http://pi.tailnet-name.ts.net:8095/ |
| WireGuard | 10.10.0.1 | http://10.10.0.1:8095/ |
| IPv6 ULA | [fd00::93] | http://[fd00::93]:8095/ |

DNS names must already resolve to a reachable published IP. IPv6 literals
in Compose short port mappings need brackets. Docker must support the
chosen host binding and IPv6 forwarding to the container. Native builds
also accept e.g. `ADMIN_ADDR=[fd00::93]:8095`. Outbound relay dials still
require IPv4. A VPN client needs a route to the host and permission to
reach the chosen ports. No particular VPN is required.

To use two interfaces at once, keep the LAN mapping above and add this
`compose.override.yaml` next to compose.yaml. Compose merges the distinct
host IP bindings. Omit ports you do not need on the VPN. The addresses must
exist before startup. Adjust port numbers if you changed them.

```yaml
services:
  quietproxy:
    ports:
      - "100.90.80.70:8095:9090"
      - "100.90.80.70:5222:5222"
      - "100.90.80.70:7777:7777"
```

Run `docker compose config --quiet`, then `docker compose up -d` and
`docker compose ps`. Test each intended network from a second device.

## Optional HTTPS

Use a certificate trusted by your clients for your chosen hostname. Add
the following keys under the same service in compose.override.yaml.
Store the certificate and key outside the repository. Grant container UID
65532 read access without making the private key world-readable.

```yaml
services:
  quietproxy:
    environment:
      ADMIN_TLS_CERT: /tls/cert.pem
      ADMIN_TLS_KEY: /tls/key.pem
    volumes:
      - /etc/quietproxy/tls:/tls:ro
```

Recreate the container and use `https://quiet.home.arpa:8095/`. The same
admin port now speaks TLS only. Restart after certificate renewal. This
does not change the relay protocol. Native builds use the same variables
with host paths. If an existing gateway terminates TLS instead, preserve
the original Host including port and the browser's Origin. Avoid rewriting
the panel path. QuietProxy ignores forwarded host headers.

## Homepage and other launchers

In Homepage's services.yaml:

```yaml
- Home:
    - QuietProxy:
        href: http://192.168.1.93:8095/profiles/main?lang=pt
        description: Pause or resume forwarding
```

Use the same URL as a normal link in Homarr, Dashy or Heimdall. Opening the
panel takes one tap and changing state takes another. Open mode skips login.
The panel blocks embedding to prevent clickjacking.

For an optional status display, add this [Custom API widget](https://gethomepage.dev/widgets/services/customapi/)
inside the QuietProxy entry, aligned with href. The dashboard server must
reach the API. This example assumes open mode on a trusted network.

```yaml
widget:
  type: customapi
  url: http://192.168.1.93:8095/api/v1/profiles/main/status
  refreshInterval: 30000
  mappings:
    - field: state
      label: Proxy
      format: text
```

For protected deployments use HTTPS or an encrypted private network and
add the following under widget, using Homepage's secret substitution.
Only share access with a dashboard you trust with control of the granted profiles.

```yaml
username: "{{HOMEPAGE_VAR_QUIETPROXY_USER}}"
password: "{{HOMEPAGE_VAR_QUIETPROXY_PASSWORD}}"
```

The widget polls GET and may lag by one interval. Do not configure polling
against action URLs. Use the panel for interactive changes or the
[control API](API.md) from a trusted server. No iframe, additional container,
front-end credential or cross-origin browser permission is needed.

Replace `main` with a stable ID such as `work`. A display name change does
not change the link. Save it as a browser bookmark or use **Add to Home
screen** in Android's browser menu. Each shortcut opens a live page with
normal access checks. A bookmark works over private HTTP and preserves the
profile path. We chose this over an install manifest requiring browser-specific
installation support. No service worker, offline controls or cached status.

In an existing SSH client such as Termius, create a local port forward
from 127.0.0.1:19090 to 127.0.0.1:9090 on the server (adjust the published
port). Connect first and bookmark http://127.0.0.1:19090/profiles/work
on the client. This tunnels administration only. The app still needs its
own route to the profile's relay ports.

## Household widget

On the development build, open `/widget` or `/widget/home2` directly.
Add `?lang=pt&theme=dark` for Portuguese and dark mode. The read-only
widget refreshes every 30 seconds. Selecting a profile opens its full
controls in a separate tab. Access follows the viewer's normal permissions.

For Homepage's built-in iframe widget, set the exact **dashboard origin**
in QuietProxy's .env, e.g. `WIDGET_ORIGIN=http://home.lan:3000`, with no
path, wildcard or trailing slash. Run `docker compose up -d`. In services.yaml
use the following example, replacing the host with the actual relay panel.

```yaml
- Home:
    - QuietProxy:
        href: http://192.168.1.93:8095/
        widget:
          type: iframe
          name: quietproxy-house
          src: http://192.168.1.93:8095/widget
          classes: h-60
```

The browser must be able to reach QuietProxy. Serve both over HTTPS when
the dashboard uses HTTPS. If the browser blocks cross-site Basic login,
open the panel directly or use the server-side Custom API example above.
Never put credentials in an iframe URL. The control panel remains protected
against embedding, even on the allowed dashboard.
