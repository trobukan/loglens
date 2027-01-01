# Loglens

[![CI](https://github.com/trobukan/loglens/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/trobukan/loglens/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/trobukan/loglens?style=flat-square&color=7985D2)](https://github.com/trobukan/loglens/releases/latest)
[![Go version](https://img.shields.io/github/go-mod/go-version/trobukan/loglens?style=flat-square&color=7985D2)](https://github.com/trobukan/loglens/blob/main/go.mod)

Which routes return the most HTTP errors? Loglens reads JSONL logs and ranks
the five routes with the most 4xx and 5xx responses.

![Loglens terminal report in Spanish: 100 valid requests, one invalid line, and seven errors for /orders](docs/demo.png)

## Real-world example: portfolio monitoring

Loglens v0.1.0 analyzes HTTP checks against my [live portfolio](https://trobukan.pages.dev/).
The checks request `/` and `/cv`, follow redirects, and record the final
HTTP status for each route as JSONL. In the
[first production run](https://github.com/trobukan/portfolio/actions/runs/53145228242),
both routes returned HTTP 200.

See the [monitoring workflow](https://github.com/trobukan/portfolio/blob/main/.github/workflows/monitor.yml)
for how the workflow creates the JSONL and publishes the Loglens report in
GitHub Actions. The report measures monitoring requests, not visitor traffic.

## Features

- Read a file or pipe logs through standard input.
- Count responses by HTTP status and rank routes by error count.
- Count malformed lines separately and keep processing valid requests.

## Installation

Download an archive and `checksums.txt` from the [latest release](https://github.com/trobukan/loglens/releases/latest).
Choose `linux` or `darwin` (macOS) for a `.tar.gz` archive, or `windows` for a
`.zip` file. Use `amd64` for x86-64 or `arm64` for 64-bit ARM, including Apple Silicon.

Before extracting, compare the archive's SHA-256 digest with its entry in
`checksums.txt`. Run `sha256sum` on Linux, `shasum -a 256` on macOS, or
`Get-FileHash -Algorithm SHA256` in PowerShell, followed by the archive name.

## Usage

From the extracted directory, try the bundled sample:

```sh
./loglens testdata/access.jsonl
```

In PowerShell, run `.\loglens.exe testdata\access.jsonl`. The report is in
Spanish. The sample includes 100 valid requests (72 HTTP 200, 12 HTTP 404
and 16 HTTP 500) and one malformed line. `/orders` leads with seven errors.

To read from standard input, omit the filename or pass `-`:

```sh
./loglens < testdata/access.jsonl
printf '%s\n' '{"path":"/orders","status":500}' | ./loglens -
```

## Input format

Each line must contain a JSON object with a nonblank `path` string and an
integer `status` from 100 to 599. Extra fields are ignored.

```jsonl
{"path":"/orders","status":500}
{"path":"/login","status":200}
{"path":"/orders","status":404}
```

## How it works

Loglens uses only the Go standard library. `bufio.Scanner` reads one line at a
time. Two maps count responses by status and errors by exact path. After the
last line, Loglens sorts the error paths by count, breaking ties by path.

For **B** input bytes and **K** distinct paths with errors, the scan takes
O(B) time on average, followed by O(K log K) comparisons. Memory depends on
the stored path strings, their counters and the line buffer. Repeated requests
to the same paths reuse existing counters.

## Limitations

- Rankings use absolute counts. A high-traffic route can lead even with a low error rate.
- `/orders` and `/orders?id=1` count as separate paths. Remove sensitive query parameters before sharing a report.
- Keep each line below 1 MiB. Exceeding the scanner limit stops the entire analysis.

## Development

With Git and Go 1.27.5 or later:

```sh
git clone https://github.com/trobukan/loglens.git
cd loglens
go build -o loglens .
./loglens < testdata/access.jsonl
go vet ./...
go test -race ./...
```

To test packaging locally with GoReleaser v2.20.7, run `goreleaser check`
and `goreleaser release --snapshot --clean`. This replaces `dist/` without
publishing. Pushing a stable `vX.Y.Z` tag triggers GitHub Actions to test
the code and publish six archives, SHA-256 checksums and release notes.

## License

[MIT](LICENSE) © 2026 João Vitor
