# Lumen v1.3.1

**mvrkydev · Windows x64 · ROCCAT Vulcan 100 AIMO**

Lumen is the new name for this RGB lighting controller. The dashboard, ten effects, FX dial controls and USB protocol work as before. The app, Windows file properties and downloads now use the shorter name.

**[Download Lumen v1.3.1 for Windows x64 (ZIP)](https://github.com/MvrkyDev/Lumen/releases/download/v1.3.1/Lumen-v1.3.1-windows-x64.zip)**

![Purple and pink lighting moving across a ROCCAT Vulcan 100 AIMO](https://raw.githubusercontent.com/MvrkyDev/Lumen/e4ca37bff2f380a7be76b68df73a2d1087a93e8f/vulcan-100-aimo.gif)

![Lumen dashboard showing Prism and the Colours dial mode](https://raw.githubusercontent.com/MvrkyDev/Lumen/e4ca37bff2f380a7be76b68df73a2d1087a93e8f/dashboard.png)

## Download and upgrade

1. Choose **Exit Lumen** in the tray to quit the previous version. Close other RGB controllers.
2. Extract `Lumen-v1.3.1-windows-x64.zip` and run `Lumen.exe`. The standalone download contains the same signed executable.
3. If the new settings folder is absent, Lumen reads the previous preferences. New changes are saved under `%APPDATA%\Lumen`. Your previous settings file stays in place.

Set the dial to FX. Hold numpad minus for half a second to switch between effects (red) and colours (green). Optional reservation can suppress numpad minus on other keyboards. Closing the window keeps Lumen in the tray. **Exit Lumen** requests onboard lighting.

## Verification

mvrkydev tested the v1.3.0 release candidate on a physical ROCCAT Vulcan 100 AIMO. The v1.3.1 update was tested in software. Other models and layouts remain unverified.

The Windows executable carries a **self-signed Authenticode signature** from **mvrkydev**. The certificate has no public certificate authority backing or trusted timestamp. Windows may report an untrusted root or show a security warning. Do not install the certificate as a trusted root.

Compare the SHA-256 hash of your download with `SHA256SUMS.txt` from a source you trust. The signing certificate’s SHA-256 fingerprint is `353DEEF1CB72949AD67140547FFEECDF05E0FFB63DAF9AFEF495AA5CC7D85C1D`.

The complete corresponding source is `Lumen-v1.3.1-source.zip`. Both ZIPs include the GPL-3.0-or-later licence materials and third-party notices. Lumen is independently developed by mvrkydev and is not affiliated with or endorsed by ROCCAT or Turtle Beach.
