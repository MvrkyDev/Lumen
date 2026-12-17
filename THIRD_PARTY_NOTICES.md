# Third-party notices

## Eruption

Copyright (c) 2019-2022, The Eruption Development Team. [Vulcan 1xx driver](https://github.com/eruption-project/eruption/blob/4884ace33ed560ba058e5fa2824b4f3852f0ca90/eruption/src/hwdevices/roccat_vulcan_1xx.rs#L1122) · GPL-3.0-or-later.

The ISO table in engine.go is attributed to Eruption. The first 128 values of EV_TO_INDEX_ISO appear in decimal in Go, with separate Windows scan codes, physical coordinates and Menu handling. The start, status and direct-mode protocol and colour packet layout also correspond to this driver. The original source did not identify its exact reference revision. The linked revision records the comparison made for v1.3.0.

Changes documented by mvrkydev on 17 December 2026 include the partial table representation, Go integration, Windows HID implementation and release handling. The upstream component is distributed without warranty. See [GNU GPL version 3](LICENSES/GPL-3.0.txt) for terms, including redistribution, modification and source requirements.

## OpenRGB

Mola19, 2021–2022. [Vulcan keyboard controller and layouts](https://github.com/CalcProgrammer1/OpenRGB/tree/0589517e2ba87a13c3c9453810637b020156da53/Controllers/RoccatController/RoccatVulcanKeyboardController) · GPL-2.0-or-later in the five controller and layout files reviewed.

The device ID and parts of the HID protocol overlap. The review did not establish direct copying of OpenRGB code. These references acknowledge the published work and identify the files compared. OpenRGB is neither bundled nor required.

## Go

The executable contains the Go runtime and standard library. The [Go licence](LICENSES/Go.txt) is included. Keep it with binary distributions.

The licence texts in LICENSES apply to the indicated third-party material. Flywheel Lumen as a whole is licensed under [GPL-3.0-or-later](LICENSE).
