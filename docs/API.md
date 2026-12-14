# HTTP API

Use the panel origin. HTTP Basic is required by default, including health.
In trusted open mode omit `-u admin`. Never put credentials in URLs.
All writes require `X-QuietProxy-Control: 1`. Browser calls must be same-origin.
There is no cross-origin grant. Use JSON for schedule and temporary actions.

| Method | Path | Success (200) |
| --- | --- | --- |
| GET | /healthz | `{"status":"ok"}` for HTTP liveness only |
| GET | /api/v1/profiles | Array of authorized status objects |
| GET | /api/v1/profiles/{id}/status | Profile status |
| POST | /api/v1/profiles/{id}/pause or /resume | Replace override indefinitely, return status |
| POST | /api/v1/profiles/{id}/override | Replace override until a future RFC 3339 instant, return status |
| DELETE | /api/v1/profiles/{id}/override | Clear either override, return status |
| GET, PUT | /api/v1/profiles/{id}/schedule | Read or replace the whole schedule, return schedule |

Legacy GET `/api/v1/status` and POST `/api/v1/pause`, `/api/v1/resume`
target **main** only. They still return `{"state":"paused"}` or
`{"state":"active"}`. Manual decisions now survive restarts.

## Example session

curl prompts for the password. Replace the deadline with a future time.
Use false for a temporary pause, true for temporary permission.

```sh
base=http://127.0.0.1:9090/api/v1
p=$base/profiles/main
control='X-QuietProxy-Control: 1'
curl -fsS -u admin "$base/profiles"
curl -fsS -u admin "$p/status"
curl -fsS -u admin -H "$control" -X POST "$p/pause"
curl -fsS -u admin -H "$control" -X POST "$p/resume"
curl -fsS -u admin -H "$control" -X PUT "$p/schedule" --json \
  '{"enabled":true,"timezone":"America/Sao_Paulo","days":["09:00-12:00,14:00-18:00","09:00-18:00","09:00-18:00","09:00-18:00","09:00-17:00","",""]}'
curl -fsS -u admin -H "$control" "$p/override" --json \
  '{"allow":true,"until":"2030-01-01T12:00:00-03:00"}'
curl -fsS -u admin -H "$control" -X DELETE "$p/override"
```

Example status for a newly created profile

```json
{"id":"main","name":"main","state":"paused","reason":"default","until":null,"remaining_seconds":0,"next_change":null,"timezone":"Local","chat_port":"5222","media_port":"7777","connections":0,"scheduled":false,"clock":"2026-12-14T09:00:00-03:00"}
```

`active` means forwarding allowed. Reasons are `manual`, `temporary`,
`schedule`, `default` and `error` (paused for storage failure).
`until` and remaining seconds describe a temporary exception.
`next_change` predicts the next change in effective permission, which may
be later than expiry. Null means no predicted change. Requests set absolute
states and never toggle. A new intervention replaces the old one.

## Schedule format

Exactly seven strings, Monday through Sunday. Use comma-separated half-open
ranges in local 24-hour time, up to 256 bytes per day. Start is inclusive,
end exclusive. Overlaps form a union. Blank adds no range. Use 00:00-24:00
for all day. A Sunday 22:00-02:00 includes Monday before 02:00.
In the development build, `Local` uses the server time zone. You can also
supply an IANA name. The current profile clock includes its UTC offset.
Port strings describe the configured pair. `connections` counts open upstream
TCP streams at the time of the request. `scheduled` indicates whether the
weekly schedule is enabled, even during an override. Legacy routes still
return only state. Missing spring minutes are skipped and repeated
fall minutes follow the same rules twice. The panel chooses the first future
occurrence of an ambiguous custom time and rejects missing times.
Tomorrow means the first minute of the next local date. Relative durations
use elapsed time. Keep the host clock accurate.

Errors are JSON, e.g. `{"error":"invalid_schedule"}`. Expect 400 for invalid
input (JSON limit 8192 bytes), 401 for missing or bad credentials, 403 for
origin, control header or legacy permission failure, 404 for an unavailable
profile, 405 for unsupported methods and 503 for busy authentication or
storage failures. Retry busy requests later. Reload status after changes.
