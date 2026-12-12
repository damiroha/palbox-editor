# Third-party materials

## Application code

The save editor and codec integration use code from
[nanachi-palsave-editor v0.3.3](https://github.com/CrecentMoonBack/nanachi-palsave-editor/tree/v0.3.3).
The project's license is in `LICENSE`. The breeding catalog is derived from
[PalCalc](https://github.com/tylercamp/palcalc); see
`internal/breeding/LICENSE-PalCalc.txt`.

## Save codec

Saving requires `nanachi_ooz.dll`, which is included in the intended Git
contents. The source checkout is excluded from Git.
`third_party/oodle/prepare-codec.sh` fetches
[zao/ooz](https://github.com/zao/ooz) revision
`ff5aeb9e45e362e8d6bb1199aa82406285dd2a18` and its submodules, then runs
the existing build script. Building requires Git, Bash, MinGW-w64 g++, and
the standard Unix tools used by that script.

The upstream ooz README describes the code as GPL version 3 or later; its
source distribution has no separate LICENSE file. Check the upstream terms and
corresponding-source requirements before distributing a built DLL or release.
Do not distribute the proprietary `oo2core*.dll`.

## Palworld data and artwork

`internal/paldata/data/` contains game-derived identifiers, statistics and
localized text based on
[palworld-save-pal](https://github.com/oMaN-Rod/palworld-save-pal) and other
reference data. Those tables remain in the repository because the editor
depends on them. The repository's code license does not establish permission
to redistribute third-party game data. Verify the applicable rights and
Pocketpair's terms before publishing.

The optional `assets/pals/`, `assets/items/` and
`web/stat-icons/*.webp` contain game-derived artwork or icons from community
projects. The portrait and item folders are intended to be included in Git;
the stat icon source files are excluded, but are embedded in the executable.
The app falls back to text when portrait and item images are absent.
Confirm the relevant rights before public distribution. These files were
sourced from [PalStudio](https://github.com/oMaN-Rod/palstudio) and
[Palworld Breeding Calculator](https://github.com/ICSharperNow/palworld-breeding-calculator).

`web/app-icon.png` and the Windows resource file `rsrc_windows_amd64.syso`
contain the app icon supplied for this project. Confirm the rights to publish
and distribute that artwork before releasing the project.
