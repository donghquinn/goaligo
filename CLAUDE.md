# goalimtalk

Go library for Kakao AlimTalk with pluggable providers. The root package holds the
provider-neutral types and the `Sender` interface; each provider lives in its own
subpackage (`aligo/`), and `goalimtalktest/` holds the test double.

- Keep the module free of third-party dependencies.
- Keep the `go` directive at 1.22 unless a newer language feature is really needed; it is the minimum Go version for every user of the library.
- Verify with `make vet test` (and `golangci-lint run` when installed).

## Go skills

Load the `golang-how-to` skill before any Go coding, review, debugging or setup task in this repository.
