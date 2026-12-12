<div align="center">
  <img src="web/app-icon.png" alt="팰박스 에디터 아이콘" width="128" />

  # 팰박스 에디터

  **팰월드 세이브를 한곳에서 살펴보고 편집하는 데스크톱 도구**

  A Windows desktop save editor for Palworld.

  **한국어** · [English](README.en.md)

  팰 관리부터 플레이어, 인벤토리와 교배 경로까지.

  ![Windows x64](https://img.shields.io/badge/Windows-x64-0078D4?style=flat-square&logo=windows&logoColor=white)
  ![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=flat-square&logo=go&logoColor=white)
  ![License](https://img.shields.io/badge/License-GPL--3.0-blue?style=flat-square)

  [시작하기](#-시작하기--getting-started) · [주요 기능](#-주요-기능--features) · [빌드](#-빌드--build) · [출처](#-이미지와-데이터--credits)
</div>

<br />

<div align="center">

## ✨ 주요 기능 / Features

</div>

- **팰 관리** — 팰 추가와 삭제, 능력치·스킬·노동 적성 편집
- **플레이어** — 레벨과 포인트, 스탯 및 힘의 석상 수치 편집
- **인벤토리 · 거점** — 아이템 검색과 추가, 슬롯 수량 변경
- **교배 경로** — 보유 팰을 활용한 최단 경로와 부모 조합 탐색
- **백업과 복원** — 적용 전 백업, 월드별 백업 관리 및 별도 파일 저장

### 실행 화면

개인 세이브 정보를 제외한 화면입니다. 동일한 UI의 개발용 브라우저 화면에서 캡처했으며, 팰 관리·플레이어·인벤토리 화면에는 예시 데이터를 사용했습니다.

| 팰 관리 | 플레이어 |
| --- | --- |
| ![예시 팰 관리 화면](output/playwright/pals.png) | ![예시 플레이어 편집 화면](output/playwright/player.png) |

| 인벤토리 · 거점 | 교배 조합 |
| --- | --- |
| ![예시 인벤토리 화면](output/playwright/inventory.png) | ![아누비스의 부모 교배 조합 화면](output/playwright/breeding.png) |

![월드 열기 화면](output/playwright/world.png)

<br />

<div align="center">

## 🚀 시작하기 / Getting Started

</div>

Windows x64에서 `PalboxEditor.exe`를 열면 독립된 데스크톱 창이 열립니다. Windows WebView2 런타임이 필요합니다. 세이브를 읽고 저장하려면 별도로 준비한 `nanachi_ooz.dll`을 실행 파일과 같은 폴더에 둡니다. 선택 사항인 팰과 아이템 아이콘은 `assets/pals`와 `assets/items`에 둡니다. 아이콘이 없으면 이름 약자가 표시됩니다.

버전별 배포본은 [Releases](https://github.com/damiroha/palbox-editor/releases)에서 확인하세요. Windows x64 ZIP을 내려받으면 압축을 풀고 폴더 안의 `PalboxEditor.exe`를 실행합니다. 공개된 릴리스가 없다면 아직 배포 준비 중입니다.

**게임 호환성:** Steam Windows의 `Level.sav` 구조를 대상으로 개발했습니다. 실제 테스트에 사용한 팰월드의 정확한 버전은 기록되지 않아 특정 버전과의 호환성은 아직 확인되지 않았습니다. Game Pass WGS와 글로벌 팰 상자는 지원하지 않습니다.

**검증 상태:** 자동 테스트는 일부 코드와 형식 검사를 수행합니다. 실제 세이브가 필요한 테스트는 공개 테스트 데이터가 없어 생략될 수 있으며, 다른 PC나 서버에서의 작동은 별도로 검증되지 않았습니다. 문제를 발견하면 [버그 제보](https://github.com/damiroha/palbox-editor/issues/new/choose)에 게임 버전과 재현 순서를 남겨 주세요.

```text
PalboxEditor.exe
nanachi_ooz.dll
assets/
  pals/
  items/
```

1. 팰월드나 전용 서버를 종료합니다.
2. 목록에서 편집할 월드를 고르고 **월드 열기**를 누릅니다. Windows Steam 기본 세이브 경로를 자동 검색합니다. 다른 경로의 세이브는 **직접 경로 입력** 아래의 **파일 찾기**로 고르거나 `Level.sav`의 전체 경로를 입력합니다.
3. **팰 관리**, **플레이어**, **인벤토리 · 거점** 탭에서 변경 사항을 모읍니다.
4. **변경 검토 · 저장**에서 대상 월드와 변경 내용을 확인한 뒤 **백업하고 월드에 적용**을 누릅니다. 바뀌는 저장 파일만 백업한 다음 열린 월드에 반영합니다. 이 PC에서 팰월드나 전용 서버가 실행 중이면 종료한 뒤 월드를 다시 엽니다.
5. **백업 관리**에서 월드별 백업을 확인하고 복원할 수 있습니다. 복원 전 현재 파일도 별도로 백업합니다. 백업 기본 경로는 `%LOCALAPPDATA%\PalboxEditor\Backups` 아래의 월드별 폴더입니다. 외부로 수정본을 가져갈 때는 검토 창의 **별도 파일로 저장**을 사용합니다.

<br />

<div align="center">

## 🎮 편집 항목 / Editing

</div>

- **팰 관리**에서는 팰 추가·삭제, 레벨·응축·개체값·친밀도·성별·각성·우두머리, 패시브와 장착 액티브 스킬, 팰 영혼과 노동 적성 추가 랭크를 편집할 수 있습니다.
- 패시브와 액티브 스킬 조합은 각각 이름을 달아 저장할 수 있습니다. 프리셋은 `%APPDATA%\PalboxEditor\presets.json`에 보관합니다.
- **플레이어**에서는 레벨, 미사용 포인트, 기본·강화 스탯과 힘의 석상 수치를 편집합니다. 별도 파일 저장에서 석상 수치를 바꾸면 필요한 플레이어 파일을 함께 ZIP에 담습니다.
- **인벤토리 · 거점**에서는 슬롯 아이콘을 선택해 수량을 바꾸거나, **아이템 추가**에서 검색해 추가할 수 있습니다. 개별 장비는 같은 장비나 같은 종류의 장비 데이터가 세이브에 있어야 추가할 수 있습니다.
- **교배 경로**의 **보유 팰 최단 경로**는 열린 월드의 팰을 출발점으로 최소 세대 경로를 찾고, 중간 단계에서 필요한 새끼의 성별을 표시합니다. 특정 플레이어를 고르면 그 플레이어의 팰과 해당 길드 거점의 소유자 미지정 팰을 사용합니다. **전체 팰 교배 조합**은 월드를 열지 않아도 목표 팰의 직접 부모 조합을 볼 수 있고, 부모 이름으로 조합을 검색할 수 있습니다. 두 방식 모두 성별이 지정된 특수 조합을 반영하며 세이브를 수정하지 않습니다.

교배 데이터는 [PalCalc v1.23.1의 교배 조합](https://github.com/tylercamp/palcalc/blob/b9ecc3536eda5a1e8779c2190caf09ce2edf7817/PalCalc.Model/breeding.json)과 [v28 종족·성별 데이터](https://github.com/tylercamp/palcalc/blob/b9ecc3536eda5a1e8779c2190caf09ce2edf7817/PalCalc.Model/db.json)를 사용합니다. 목표 패시브 경로는 유전 성공을 가정하며 유전 확률과 특수 제한은 계산하지 않습니다. 업데이트로 교배 조합이 바뀌면 데이터 갱신이 필요합니다.

월드의 `Level.sav`를 대상으로 합니다. Game Pass의 WGS 저장소와 글로벌 팰 상자는 이 버전의 입력 범위 밖입니다. 팰의 파티·팰박스 구분에는 월드 폴더 안의 `Players` 세이브, 거점 구분에는 `Level.sav`의 거점 정보를 사용합니다.

내보낼 때 입력 파일이 열린 시점과 같은지 검사합니다. 편집 전 GVAS를 다시 인코딩해 원본과 바이트 단위로 비교하고, 편집 후 재압축한 파일을 다시 풀어 내용이 일치하는지 확인합니다. 앱은 별도의 HTTP 포트를 열지 않습니다.

<br />

<div align="center">

## 🎨 이미지와 데이터 / Credits

</div>

### 팰 프로필 아이콘

목록과 상세 화면, 팰 추가 미리보기 및 교배 경로에 `assets/pals/index.json`으로 연결한 로컬 그림을 표시합니다. 그림이 없는 경우에는 이름으로 만든 작은 표식이 표시됩니다.

팰 이미지 저작권은 Pocketpair 등 각 권리자에게 있습니다. 도감과 종족을 대조하고, PalStudio의 공개 데이터에서 프로필 그림을 가져왔습니다. 달의 군주 레이드 변형은 palworld.tools의 그림을 사용하며, 손 부위에는 같은 달의 군주의 대표 그림을 표시합니다. [Palworld Database Wiki](https://paldb.cc/ko/Pals_Table) · [PalStudio 이미지 출처](https://github.com/oMaN-Rod/palstudio/tree/69213343cbc42abeef8e68b249efad655f17649a/psp-ui/src/lib/assets/img) · [달의 군주 이미지 출처](https://www.palworld.tools/pals/moon-lord-raid)

인벤토리 아이콘도 같은 PalStudio 스냅샷을 참고해 `assets/items`에 로컬로 저장합니다. 이미지가 없는 아이템은 슬롯에 이름 약자가 표시됩니다.

팰 영혼과 노동 적성 아이콘은 PalStudio와 [Palworld Breeding Calculator의 게임 아이콘](https://github.com/ICSharperNow/palworld-breeding-calculator/tree/2d622d64140fc90b1ac913c139d91dfd150d15dd/data/raw/workicons)에서 가져왔습니다.

<br />

<div align="center">

## 🛠️ 빌드 / Build

</div>

Go 1.23 이상을 사용하는 Windows x64 환경에서 실행합니다.

- 개발 중에는 프로젝트 폴더에서 `go run -tags production .`으로 현재 소스를 실행할 수 있습니다.
- EXE와 DLL은 소스 저장소에서 제외하며 릴리스 ZIP에 포함합니다. 소스에서 세이브 기능을 사용하려면 Git, Bash, MinGW-w64 g++을 설치하고 `bash third_party/oodle/prepare-codec.sh`로 DLL을 준비합니다.
- GitHub Actions는 Windows에서 테스트하고, 버전 태그에 대해 ZIP과 SHA-256이 포함된 릴리스 초안을 만듭니다. 게시 전 검사와 권리 확인 절차는 [RELEASING.md](RELEASING.md)를 참고하세요.
- 노동 적성·영혼 아이콘은 소스 저장소에 포함되며 빌드 시 실행 파일에 들어갑니다.
- 코드, 게임 유래 데이터와 이미지의 출처 및 배포 전 확인 사항은 [THIRD_PARTY.md](THIRD_PARTY.md)를 참고하세요.

직접 빌드할 때는 다음 명령을 사용합니다.

```powershell
go run github.com/tc-hib/go-winres@v0.3.3 make --in winres.json --arch amd64
go build -tags production -trimpath -ldflags '-H=windowsgui' -o PalboxEditor.exe .
```

런타임과 코덱 코드는 [나나치 v0.3.3](https://github.com/CrecentMoonBack/nanachi-palsave-editor/tree/v0.3.3)의 GPL-3.0 코드를 기반으로 합니다. `internal`에 저장 코덱과 참조 데이터를 포함했고, 나머지 Go 파일과 `web`에 화면과 편집·내보내기 흐름을 구현했습니다.
