# Changelog

## 1.0.0 - 2026-11-30

First release.

- `port`: who is listening on a TCP port, and `--kill` to stop it. Windows (netstat + taskkill), Linux (/proc), macOS (lsof).
- `jwt`: decode a token locally, with expiry shown in plain words. Never verifies signatures.
- `epoch`: Unix timestamp to date and back. Guesses seconds, milliseconds, microseconds or nanoseconds.
- `envdiff`: compare two .env files by key. Values stay hidden unless you pass `--show`. Exit code 1 when they differ, so it works in scripts.
- `uuid`: random v4 or time-ordered v7.
- One static binary, standard library only, no network.
