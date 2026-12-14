# Local control API

The panel and API share the admin listener, authentication and origin
checks. All endpoints, including health, require HTTP Basic by default.
In open mode every reachable client has full control. There is no separate
read-only role. Keep credentials out of URLs. Use TLS or a private encrypted
tunnel for credentials.

| Method | Path | Example 200 response |
| --- | --- | --- |
| GET | /healthz | `{"status":"ok"}` |
| GET | /api/v1/status | `{"state":"paused"}` |
| POST | /api/v1/pause | `{"state":"paused"}` |
| POST | /api/v1/resume | `{"state":"active"}` |

Health means the admin service can answer, including while paused. State
describes forwarding policy only. Repeated actions are idempotent. No
request body is needed. An empty POST still requires the header
`X-QuietProxy-Control: 1`. It prevents a cross-site form from submitting
commands and forces preflight for cross-origin browser scripts. It is public
and cannot authenticate a client. No CORS permissions are granted.

Run on the host. curl prompts for the password. Adjust the username and
base address as needed. Omit `-u admin` when authentication is disabled.

```sh
base=http://127.0.0.1:9090
curl -fsS -u admin "$base/healthz"
curl -fsS -u admin "$base/api/v1/status"
curl -fsS -u admin -X POST -H 'X-QuietProxy-Control: 1' "$base/api/v1/pause"
curl -fsS -u admin -X POST -H 'X-QuietProxy-Control: 1' "$base/api/v1/resume"
```

API errors have a single string field, e.g. `{"error":"unauthorized"}`.
Expect 401 for missing or bad credentials, 403 for an origin rejection or
missing control header, 404 for unknown API paths and 405 with Allow for
an incorrect method. GET never changes state.
