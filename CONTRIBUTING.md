# Contributing

Please discuss changes first. Only submit work you have the right to contribute under [GPL-3.0-or-later](LICENSE).

Keep changes small and retain the single Go package unless there is a clear reason to split it. Run [the Windows build](BUILD.md) and include a regression test. Describe which checks used fake devices and which used hardware. For device changes include model, VID/PID, layout, firmware if known, disconnect behaviour and whether onboard lighting returned.

For a new map or report, document its origin, revision, permission and any changes. Keep vendor binaries, firmware, private logs and personal settings out of the tree. Use [private reporting](SECURITY.md) for vulnerabilities.
