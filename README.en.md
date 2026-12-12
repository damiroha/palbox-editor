<div align="center">
  <img src="web/app-icon.png" alt="Palbox Editor icon" width="128" />

  # Palbox Editor

  **A Windows desktop save editor for Palworld**

  Manage Pals, players, inventory, and breeding paths in one place.

  ![Windows x64](https://img.shields.io/badge/Windows-x64-0078D4?style=flat-square&logo=windows&logoColor=white)
  ![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=flat-square&logo=go&logoColor=white)
  ![License](https://img.shields.io/badge/License-GPL--3.0-blue?style=flat-square)

  [한국어](README.md) · **English**

  [Features](#-features) · [Getting started](#-getting-started) · [Editing details](#-editing-details) · [Credits](#-credits) · [Build](#-build)
</div>

<br />

## ✨ Features

- **Pal management** — Add or delete Pals and edit their stats, skills, and work suitability.
- **Players** — Edit levels, points, stats, and Statue of Power values.
- **Inventory and bases** — Find and add items or change quantities in slots.
- **Breeding paths** — Explore parent combinations and shortest paths using Pals you own.
- **Backup and restore** — Back up files before applying changes, manage backups, or export modified files separately.

<br />

## 🚀 Getting started

Run `PalboxEditor.exe` on Windows x64. The app requires the Windows WebView2 runtime. Place `nanachi_ooz.dll` beside the executable to read and write saves. Pal and item icons in `assets/pals` and `assets/items` are optional; initials are shown when an icon is missing.

Screenshots show the development browser interface without personal save data. The Pal management, player and inventory screens use illustrative data.

| Pal management | Player |
| --- | --- |
| ![Example Pal management](output/playwright/pals.png) | ![Example player editor](output/playwright/player.png) |

| Inventory | Breeding combinations |
| --- | --- |
| ![Example inventory](output/playwright/inventory.png) | ![Anubis breeding combinations](output/playwright/breeding.png) |

![Open world screen](output/playwright/world.png)

Download a Windows x64 ZIP from [Releases](https://github.com/damiroha/palbox-editor/releases), extract it, and run the executable. If there is no published release, distribution is still being prepared.

**Game compatibility:** Developed for Steam Windows `Level.sav` files. The exact game version used for local testing was not recorded, so no game version is yet confirmed compatible. Game Pass WGS and the global Pal storage are not supported.

**Validation:** Automated tests cover code and format checks; tests requiring a real save may be skipped because no public fixture is included. Other PCs and servers have not been independently verified. Please [report bugs](https://github.com/damiroha/palbox-editor/issues/new/choose) with your game version and reproduction steps.

```text
PalboxEditor.exe
nanachi_ooz.dll
assets/
  pals/
  items/
```

The application interface currently uses Korean labels:

1. Close Palworld or the dedicated server.
2. Select a world and click **월드 열기** (Open world). The app searches the default Windows Steam save location. For another location, use **파일 찾기** (Browse) under **직접 경로 입력** (Enter path), or enter the full path to `Level.sav`.
3. Make changes in **팰 관리** (Pals), **플레이어** (Players), and **인벤토리 · 거점** (Inventory and bases).
4. Under **변경 검토 · 저장** (Review and save), check the world and changes, then select **백업하고 월드에 적용** (Back up and apply to world). Only changed save files are backed up. If the game or server is running on this PC, close it and reopen the world first.
5. Use **백업 관리** (Backup management) to view and restore world backups. The current files are backed up before restoration. Backups are stored by default under `%LOCALAPPDATA%\PalboxEditor\Backups` in a folder for each world. To export modified files instead, choose **별도 파일로 저장** (Save as separate files) in the review screen.

<br />

## 🎮 Editing details

- Edit Pal level, condensation, individual values, friendship, gender, awakening, boss status, passive and equipped active skills, Pal Souls, and additional work suitability ranks. Pals can also be added or deleted.
- Save named passive and active skill presets in `%APPDATA%\PalboxEditor\presets.json`.
- Edit player level, unspent points, base and enhanced stats, and Statue of Power values. When exporting Statue of Power changes separately, the required player files are included in a ZIP.
- Change item quantities or search for items to add. Adding individual equipment requires existing save data for the same equipment or equipment of the same type.
- Find a minimum-generation breeding path using Pals in the open world, including the required sex of intermediate offspring. When a player is selected, the search uses that player's Pals and unassigned Pals at that player's guild bases. The full combination search works without opening a world and supports searching by parent name. Both searches account for special sex-specific combinations and do not modify the save.

Breeding data comes from [PalCalc v1.23.1 combinations](https://github.com/tylercamp/palcalc/blob/b9ecc3536eda5a1e8779c2190caf09ce2edf7817/PalCalc.Model/breeding.json) and its [v28 species and sex data](https://github.com/tylercamp/palcalc/blob/b9ecc3536eda5a1e8779c2190caf09ce2edf7817/PalCalc.Model/db.json). Paths targeting passive skills assume successful inheritance; inheritance probabilities and special restrictions are not calculated. Breeding data may need updating after game changes.

The editor targets a world's `Level.sav`. Game Pass WGS storage and the global Palbox are outside the scope of this version. Party and Palbox placement uses the world's `Players` saves, while base placement uses base information in `Level.sav`.

Before export, the app checks whether the input file has changed since it was opened. It verifies an unmodified GVAS re-encoding against the original byte for byte, then decompresses the edited output to verify its contents. The app does not open an HTTP port.

<br />

## 🎨 Credits

Pal images are linked through `assets/pals/index.json`; missing images fall back to initials. Pal images belong to Pocketpair and their respective rights holders. Profile images are sourced from [PalStudio](https://github.com/oMaN-Rod/palstudio/tree/69213343cbc42abeef8e68b249efad655f17649a/psp-ui/src/lib/assets/img), with species cross-checked against [Palworld Database Wiki](https://paldb.cc/ko/Pals_Table). Moon Lord raid variants use [palworld.tools images](https://www.palworld.tools/pals/moon-lord-raid); the hand parts use the main Moon Lord image.

Inventory icons in `assets/items` use the same PalStudio snapshot. Pal Soul and work suitability icons come from PalStudio and [Palworld Breeding Calculator](https://github.com/ICSharperNow/palworld-breeding-calculator/tree/2d622d64140fc90b1ac913c139d91dfd150d15dd/data/raw/workicons). See [THIRD_PARTY.md](THIRD_PARTY.md) for code, game-derived data and image credits, and distribution considerations.

<br />

## 🛠️ Build

Build on Windows x64 with Go 1.23 or later.

- For development, run `go run -tags production .` from the project folder.
- EXE and DLL files are distributed in release ZIPs, rather than the source tree. The repository includes `assets/pals` and `assets/items`; save files and temporary build output are excluded.
- To prepare the codec from a fresh checkout, install Git, Bash, and MinGW-w64 g++, then run `bash third_party/oodle/prepare-codec.sh` from the project root.
- GitHub Actions runs Windows tests and prepares a draft release ZIP and checksum for version tags. See [RELEASING.md](RELEASING.md). Work suitability and soul icons are embedded in source builds.

Build the executable with:

```powershell
go run github.com/tc-hib/go-winres@v0.3.3 make --in winres.json --arch amd64
go build -tags production -trimpath -ldflags '-H=windowsgui' -o PalboxEditor.exe .
```

The runtime and codec are based on GPL-3.0 code from [Nanachi v0.3.3](https://github.com/CrecentMoonBack/nanachi-palsave-editor/tree/v0.3.3). The `internal` directory contains the save codec and reference data; the remaining Go files and `web` implement the interface and editing/export flow.
