# Changelog

## v1.3.0 · 17 December 2026

First stable release by mvrkydev.

- Adds Windows version information and a self-signed Authenticode signature from mvrkydev.
- Licensed under [GPL-3.0-or-later](LICENSE).
- Includes ten effects, individual colour settings, FX dial control and tray operation.
- Makes numpad-minus reservation opt-in when no preference exists.
- Filters dial reports before queueing and clears stale reaction data.
- Requests a disconnect on suspend and session shutdown. Reports failures during direct-mode rollback.
- Restricts DLL loading to Windows system libraries and bounds the settings read.
- Shares the route builder between Sprite and Volt. Adds Windows regression tests and a reproducible build.
