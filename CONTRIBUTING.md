# Contributing

Submit changes in a pull request against `main`. The repository owner
@erickfaria reviews external contributions across all paths. Please request
another review after pushing changes to an approved pull request.

Read AGENTS.md. Start a small feature branch, explain the use case, include
local tests and update both UI languages. Use synthetic TCP peers for tests.
Run gofmt, go vet ./... and go test -race ./... before submitting changes.
Report device results separately without personal data.

Contributions are under AGPL-3.0-only. Provide corresponding source and
build instructions when distributing binaries. Modified versions used over
a network must prominently offer their corresponding source to remote users
as required by section 13. Keep the Go BSD notice with binary distributions
(the image includes it under /licenses/Go). The standard library's permissive
license is compatible with the project license. No third-party Go modules
or upstream proxy code are included. The MIT reference informed protocol
behavior only. Review licenses and retain notices before importing any code.
