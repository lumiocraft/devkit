<h1 align="center">Lumio Dev</h1>

<p align="center">
  <a href="https://github.com/lumiocraft/lumio-dev/actions/workflows/ci.yml"><img src="https://github.com/lumiocraft/lumio-dev/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/lumiocraft/lumio-dev/releases/latest"><img src="https://img.shields.io/github/v/release/lumiocraft/lumio-dev?color=555555" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/lumiocraft/lumio-dev?color=555555" alt="License: MIT"></a>
  <img src="https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-555555" alt="Platform">
</p>

<p align="center">
  Small developer utilities that work offline, in one binary.<br>
  Who is using port 3000? What is in this JWT? What time is 1700000000? What differs between my two .env files?<br>
  No website to paste secrets into. No network. No dependencies.
</p>

<p align="center">
  <a href="../../releases/latest"><b>Download</b></a> (Windows, macOS, Linux; amd64 and arm64)
  &nbsp;|&nbsp;
  <a href="#commands">Commands</a>
  &nbsp;|&nbsp;
  <a href="#build-it-yourself">Build it yourself</a>
</p>

---

## Real output

Recorded by this repo's CI on a Linux runner, not typed by hand ([raw text](assets/real-output.txt)). The picture is the same text drawn on a charcoal backdrop. The JWT is a made-up demo token, and its command line is shortened in the picture.

![Real lumio-dev output](assets/real-output.png)

## Why

Every developer meets the same few small problems. `EADDRINUSE: address already in use :::3000` and no idea which process has it. A JWT that needs decoding, so it gets pasted into a random website. An epoch time in a log. Two `.env` files that should match and do not, where printing both means leaking secrets into a terminal or a chat. Lumio Dev does each of these in one command, locally.

## Commands

### `lumio-dev port <number> [--kill] [--force]`

```text
$ lumio-dev port 3000
port 3000: node.exe (pid 5150) on 0.0.0.0:3000
add --kill to stop it

$ lumio-dev port 3000 --kill
port 3000: node.exe (pid 5150) on 0.0.0.0:3000
stopped pid 5150
```

Uses `netstat` and `taskkill` on Windows, `/proc` on Linux and `lsof` on macOS. `--force` sends SIGKILL instead of SIGTERM on macOS and Linux. On Linux, another user's process may need `sudo` to be seen.

### `lumio-dev jwt [token]`

Decodes a JWT without leaving your machine. Pass the token, or pipe it in (`pbpaste | lumio-dev jwt`). A leading `Bearer ` is fine.

```text
$ lumio-dev jwt eyJhbGciOi...
HEADER
{ "alg": "HS256", "typ": "JWT" }
PAYLOAD
{ "exp": 1700000000, "sub": "123" }
exp  2023-11-14T22:13:20Z  EXPIRED 1111d ago
signature present, NOT verified (this tool never checks signatures)
```

It reads the token, it does not trust it. Never use a decoded token to decide who someone is.

### `lumio-dev epoch [value]`

Timestamp to date, date to timestamp, or the current time with no argument. It guesses seconds, milliseconds, microseconds or nanoseconds from the size. Dates can be `2023-11-14`, `2023-11-14 22:13:20` or RFC 3339.

```text
$ lumio-dev epoch 1700000000
seconds       1700000000
milliseconds  1700000000000
UTC           2023-11-14T22:13:20Z
local         2023-11-15 00:13:20 EET (+02:00)
```

### `lumio-dev envdiff <a.env> <b.env> [--show]`

```text
$ lumio-dev envdiff .env .env.example
only in .env (1)
  STRIPE_KEY
only in .env.example (1)
  NEW_FLAG
different value (1)
  API_URL
same: 12 keys
```

Compares by key. Values are hidden, so the output is safe to paste into an issue or a chat. `--show` prints values of keys that differ. Exit code is 1 when the files differ, so it works in CI.

### `lumio-dev uuid [-n 5] [--v7]`

Random v4 UUIDs, or time-ordered v7 UUIDs that sort by creation time (good database keys).

## Install

Download the zip or tar.gz for your system from the [latest release](../../releases/latest), unpack it and put `lumio-dev` somewhere on your `PATH`. Check it with `SHA256SUMS.txt`.

> On Windows, SmartScreen may warn because the exe is new and not code-signed. **More info**, then **Run anyway**, or [build it yourself](#build-it-yourself).

## Privacy

No network code at all. Nothing is logged, cached or written to disk. Tokens and env files are read, processed in memory and dropped.

## Build it yourself

You need [Go](https://go.dev/dl/) 1.22 or newer.

```sh
git clone https://github.com/lumiocraft/lumio-dev.git
cd lumio-dev
go test ./...
go build -o lumio-dev ./cmd/lumio-dev
```

Standard library only.

## Known limits

- `port` handles TCP listeners only, not UDP.
- `jwt` decodes only. It does not verify signatures or fetch keys, by design.
- `envdiff` understands the common `KEY=value` format with `export`, quotes and comments. It does not expand `${VAR}` references.
- Tested by unit tests on Linux, Windows and macOS runners in CI, including a real listener test on Linux. The Windows and macOS `port` paths are covered by parser tests on sample output, not by a person running them on a real machine.

## License

MIT, see [LICENSE](LICENSE).

<p align="center">
  Made by <b>Lumio</b>: small, useful and fun things for your desktop.<br>
  <a href="https://payhip.com/lumiodigitalshop">Payhip</a> &middot;
  <a href="https://www.redbubble.com/people/LumioDesignsCo/shop">Redbubble</a> &middot;
  <a href="https://ko-fi.com/lumiostudio">Ko-fi</a>
</p>
