# Changelog

## 1.0.2 - 2026-12-03

Release re-cut so the download file names match the product name. No code change from the previous version.

## 1.0.1

Docs only. The Go code is unchanged.

- `assets/real-output.png` is redrawn from the unchanged `assets/real-output.txt` on a flat warm charcoal backdrop with cream text and amber prompts. The old picture used a blue-black backdrop and a purple highlight.
- No web assets or service worker in this repo.

## 1.0.0 - 2026-11-30

First release.

- `port`: who is listening on a TCP port, and `--kill` to stop it. Windows (netstat + taskkill), Linux (/proc), macOS (lsof).
- `jwt`: decode a token locally, with expiry shown in plain words. Never verifies signatures.
- `epoch`: Unix timestamp to date and back. Guesses seconds, milliseconds, microseconds or nanoseconds.
- `envdiff`: compare two .env files by key. Values stay hidden unless you pass `--show`. Exit code 1 when they differ, so it works in scripts.
- `uuid`: random v4 or time-ordered v7.
- One static binary, standard library only, no network.
