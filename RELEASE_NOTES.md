# Flywheel Lumen v1.3.0

**mvrkydev · Windows x64 · GPL-3.0-or-later**

Flywheel Lumen controls the ROCCAT Vulcan 100 AIMO over USB. Pick one of ten effects, choose a colour and leave the lights running in the system tray. No Swarm, OpenRGB, extra driver, account or installer is required.

## Downloads

- **Flywheel-Lumen-v1.3.0-windows-x64.zip** includes the portable executable, instructions and licence notices. Extract it and run `Flywheel-Lumen.exe`.
- **Flywheel-Lumen.exe** is the same signed executable for standalone use.
- **Flywheel-Lumen-v1.3.0-source.zip** contains the complete corresponding source, Windows version resource, build script and tests.
- **SHA256SUMS.txt** lists the final file hashes.

## Using the keyboard

Close other RGB controllers before starting Lumen. It tries to connect once at launch. Set the dial to FX and hold numpad minus for half a second to switch between effects (red) and colours (green). Reservation defaults to off for new users. Enabling it can suppress numpad minus on other keyboards too.

Closing the window keeps Lumen running. Choose **Exit Lumen** to request onboard lighting. After sleep or unplugging, click **Connect** if offline. A forced stop may leave a static frame until you replug the keyboard.

## Compatibility and verification

mvrkydev physically tested the release candidate on a **ROCCAT Vulcan 100 AIMO**. The stable build retains its lighting, input and USB code. Changes from the tested build cover branding, version metadata and signing. The layout assumes UK ISO. Other models and layouts are unverified.

The Windows executable carries a **self-signed Authenticode signature** from **mvrkydev**. The certificate has no public certificate authority backing or trusted timestamp. Windows may report an untrusted root or show a security warning. Do not install the certificate as a trusted root.

Compare the SHA-256 hash of your download with `SHA256SUMS.txt` from a source you trust. The signing certificate’s SHA-256 fingerprint is `353DEEF1CB72949AD67140547FFEECDF05E0FFB63DAF9AFEF495AA5CC7D85C1D`.

Flywheel Lumen is independently developed by mvrkydev and is not affiliated with or endorsed by ROCCAT or Turtle Beach. The source and Windows archives include the GPL v3 text and third-party notices.
