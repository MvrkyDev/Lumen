# Lumen – ROCCAT Vulcan 100 AIMO RGB Lighting Controller

**mvrkydev · v1.3.1 · Windows x64**

Control your keyboard lighting with the dial or the on-screen keyboard. Lumen uses Windows HID directly. You can run it from a folder without an installer, Swarm, OpenRGB, Python or an extra driver.

**[Download Lumen v1.3.1 for Windows x64 (EXE)](https://github.com/MvrkyDev/Lumen/releases/download/v1.3.1/Lumen.exe)**

![Purple and pink lighting moving across a ROCCAT Vulcan 100 AIMO](https://raw.githubusercontent.com/MvrkyDev/Lumen/e4ca37bff2f380a7be76b68df73a2d1087a93e8f/vulcan-100-aimo.gif)

![Lumen dashboard with Prism selected and the dial set to Colours](https://raw.githubusercontent.com/MvrkyDev/Lumen/e4ca37bff2f380a7be76b68df73a2d1087a93e8f/dashboard.png)

## Download

For the executable with documentation, choose `Lumen-v1.3.1-windows-x64.zip` from [GitHub Releases](https://github.com/mvrkydev/Lumen/releases). The complete source is available in `Lumen-v1.3.1-source.zip`.

The Windows executable carries a **self-signed Authenticode signature** from **mvrkydev**. The certificate has no public certificate authority backing or trusted timestamp. Windows may report an untrusted root or show a security warning. Do not install the certificate as a trusted root.

Compare the SHA-256 hash of your download with `SHA256SUMS.txt` from a source you trust. The signing certificate’s SHA-256 fingerprint is `353DEEF1CB72949AD67140547FFEECDF05E0FFB63DAF9AFEF495AA5CC7D85C1D`.

## First run

1. Plug in one Vulcan 100 AIMO and close other RGB controllers.
2. Run the downloaded `Lumen.exe` as a normal user. If you chose the ZIP, extract it first.
3. Lumen tries to connect once at launch. If the keyboard is offline, click the status at the top right for details. You can still preview the effects. Click **Connect** when ready.
4. Pick an effect, then click a colour swatch. Each effect remembers its colour. **Original** resets the selected effect's hue. **Pause** freezes motion while Lumen keeps control of the lights.

## Dial and numpad minus

Set the keyboard dial to **FX**. Hold **numpad −** for half a second to switch modes. Release it before switching again. You can also click the minus key in the preview or select a mode on the dashboard.

| Numpad − light | Turn the dial to |
| --- | --- |
| Red · Effects | Step through the ten effects, wrapping at either end |
| Green · Colours | Shift the current effect's hue by 15° per step |

**Reserve numpad −** is off on a fresh install. With it off, holding the key still changes modes and the active app can receive minus characters. With it on, Lumen asks Windows to swallow both taps and holds while connected. This can affect **every keyboard on the desktop**, including a second keyboard. The main hyphen is unaffected. Turn reservation off for normal keypad use. If the button reads unavailable, Windows did not install the hook. Earlier saved preferences carry over.

## Effects

| Effect | What you’ll see |
| --- | --- |
| Solaris | A gold sun on the numpad sends a beam across blue and purple keys. |
| Abyss | A glowing creature crosses deep water with a curling wake. |
| Ember | Red and orange flames rise into yellow tips. |
| Sprite | A single coloured light moves from key to key on white. |
| Sunwake | A wave rises towards the sun in the upper right. |
| Volt | A branching spark leaves a fading trail across dark keys. |
| Prism | A pink and violet wave spreads from the bottom right. |
| Aurora | Green and violet bands drift across the keyboard. |
| Matrix | Green rain falls in columns at different speeds. |
| Orbit | Two lights circle the keyboard with short blue and pink trails. |

All except Sprite react to key presses by default. Click a key in the preview to try it.

## Tray and shutdown

Minimise, close the window or choose **Hide to tray** to keep the lights running. Click the tray icon to reopen Lumen. Right-click for effects, dial mode, connection controls and **Exit Lumen**.

Use **Disconnect** to keep the preview open or **Exit** to quit. Lumen sends a green fallback frame and requests onboard lighting. It reuses a valid onboard mode when available. This cannot guarantee an exact colour or profile restore.

After unplugging, reconnecting or waking Windows, check the status and click **Connect** if offline. Lumen requests a disconnect on sleep and session shutdown. A crash, forced stop, stalled driver or loss of power can prevent cleanup. If the lights stick, exit competing controllers, unplug the keyboard and plug it back in.

## Compatibility

mvrkydev tested the v1.3.0 release candidate on a physical **ROCCAT Vulcan 100 AIMO**. Version 1.3.1 uses the same lighting, dial and USB code. Detection targets USB `1E7D:307A` and the layout assumes 105-key UK ISO. Other layouts or firmware with the same ID might connect with different key positions or dial behaviour. Other IDs, including related Vulcan models with different IDs, are unsupported.

## Input and settings

While connected, Windows can deliver background keyboard events from multiple devices. Lumen filters by device for reactions. It uses held keys and up to 40 short-lived ripple positions and times in memory. Optional reservation uses a desktop-wide low-level keyboard hook. Lumen does not build a typing history, convert input into text, write keystrokes to disk or send them over a network. Reactive lights can reveal key locations to someone watching. **Disconnect** stops input handling.

Preferences live in `%APPDATA%\Lumen\collection-settings.json`. If the Lumen folder is missing, Lumen reads your earlier settings when available. Exit before deleting the settings file and keep the folder to reset settings. There are no accounts, ads, analytics or update checks.

## Build and project files

On Windows x64, put Go 1.27.5 and windres on PATH, extract the source and run `.\build.ps1` in PowerShell. See [Build and verification](BUILD.md), [changes](CHANGELOG.md), [security](SECURITY.md) and [contributing](CONTRIBUTING.md).

## Licence

Copyright © 2026 mvrkydev. Third-party material retains its original notices.

Lumen is free software. You may redistribute and modify it under the [GNU General Public License](LICENSE) as published by the Free Software Foundation, either version 3 or, at your option, any later version (GPL-3.0-or-later).

Lumen comes without warranty, including any implied warranty of merchantability or fitness for a particular purpose. See the [third-party notices](THIRD_PARTY_NOTICES.md) for component credits and terms.

Lumen is independently developed by mvrkydev. It is not affiliated with or endorsed by ROCCAT or Turtle Beach. Product names identify the hardware.
