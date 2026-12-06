# ROM coverage

Generated 2026-12-05T15:03:30Z by `cmd/catalogue-gen`.

chip-8-database: 521 programs, 585 ROMs.

| Source | Unique ROMs | In database | Missing |
|---|---|---|---|
| chip8Archive | 104 | 104 | 0 |
| kripod/chip8-roms | 106 | 106 | 0 |
| Timendus CHIP-8 test suite | 8 | 8 | 0 |
| Matthew Mikolay's CHIP-8 programs | 6 | 6 | 0 |
| 3D Viper Maze (Timendus) | 1 | 1 | 0 |
| 3D VIP'r Maze (Timendus) | 2 | 2 | 0 |
| Octojam games from itch.io (extracted by maxisimonazzi; temporary copy hosted by Chippie) | 68 | 68 | 0 |
| Octojam games from itch.io (via maxisimonazzi/chip8-emulator) **(gone†)** | 68 | 68 | 0 |
| Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8) | 177 | 141 | 36 |
| Alien-Inv8sion (Timendus) | 1 | 1 | 0 |
| Hosted by Chippie (from Zophar and David Winter) | 18 | 18 | 0 |
| **All combined** | **365** | **329** | **36** |

† The repository returns 404, so its ROMs couldn't be downloaded and hashed. These are the entries kept from the previous `sources.json`; its ROMs that aren't in chip-8-database aren't known any more.

Downloadable ROMs in the manifest: 329 of 586 in the database and Chippie's overlay.

## Chippie's overlay (pending upstream)

Additions and corrections in `assets/catalogue/overlay.json`. `catalogue-gen` deletes the "done" ones (upstream has them) from it as it writes this report.

- change Sokoban: keys: waiting for https://github.com/chip-8/chip-8-database/pull/36
- change Loopz: keys, description: waiting for https://github.com/chip-8/chip-8-database/pull/36
- change Loopz: keys: waiting for https://github.com/chip-8/chip-8-database/pull/36
- change Astro Dodge: keys: waiting for https://github.com/chip-8/chip-8-database/pull/36
- change Astro Dodge: keys: waiting for https://github.com/chip-8/chip-8-database/pull/36
- change SuperWorm V4: keys: waiting for https://github.com/chip-8/chip-8-database/pull/36
- change Climax Slideshow - Part 1: keys, description: waiting for https://github.com/chip-8/chip-8-database/pull/36
- change Climax Slideshow - Part 2: keys, description: waiting for https://github.com/chip-8/chip-8-database/pull/36
- change Alien-Inv8sion: keys: waiting for https://github.com/chip-8/chip-8-database/pull/36
- change Matches: description: waiting for https://github.com/chip-8/chip-8-database/pull/36
- change Business Is Contagious: keys: waiting for https://github.com/chip-8/chip-8-database/pull/36
- add Depot: waiting for https://github.com/chip-8/chip-8-database/pull/38

## Not in chip-8-database

- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/Blockout [Steve Houk].c8x`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/Color Kaleidoscope [Steve Houk, 1978].c8x`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/ColourTest.c8x`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/ETI660 Hybrids/Maze 2 (ETI660 Hybrid).ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/ETI660 Hybrids/Music Maker (ETI660 Hybrid) [Peter Collins, 198x].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/ETI660 Hybrids/Pong (ETI660 Hybrid).ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/ETI660 Hybrids/Space Invaders (ETI660 Hybrid) [P. Easdown,198x].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/ETI660 Hybrids/Wipeout (ETI660 hybrid) [W.F. Kreykes, 1982].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/Hybrids/Bingo [Andrew Modla] (hybrid).ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/Hybrids/Blackjack [Andrew Modla] (hybrid).ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/Hybrids/Boot-128 (hybrid).ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/Hybrids/Message Center [Andrew Modla] (hybrid).ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/Hybrids/Video Display Drawing Game [Joseph Weisbecker] (hybrid).ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/Pinball [Andrew Modla].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Chip-8X and Hybrids/SoundTest.c8x`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/Henry/SuperChipFontTest.c8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/MegaChip8 Demos/Mega Minimal [Revival Studios, 2007].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/MegaChip8 Demos/Mega Particle Demo [zeroZshadow, 2008].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/MegaChip8 Demos/MegaMaze [David Winter, 2007].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/MegaChip8 Demos/MegaSirpinski [Sergey Naydenov, 2010].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/MegaChip8 Demos/Twister Demo [Revival Studios, 2007].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Games/Field! [Al Roland, 1993] (alt).ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Games/Sokoban [Hap, 2006] (alt).ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Test Programs/BMP Viewer (16x16 tiles) (MAME) [IQ_132].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Test Programs/BMP Viewer (Google) [IQ_132].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Test Programs/BMP Viewer - Flip-8 logo [Newsdee, 2006].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Test Programs/BMP Viewer - Kyori (SC example) [Hap, 2005].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Test Programs/BMP Viewer - Let's Chip-8! [Koppepan, 2005].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Test Programs/Emutest [Hap, 2006].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Test Programs/Font Test [Newsdee, 2006].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Test Programs/SC Test.ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Test Programs/SCHIP Test [iq_132].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Test Programs/Scroll Test (modified) [Garstyciuks].ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Test Programs/Scroll Test.ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Test Programs/SuperChip Test.ch8`
- Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8): `games/SuperChip Test Programs/Test128.ch8`

## chip8Archive vs chip-8-database

The database wins; these are candidates for upstream fixes.

- Chipcross (83300ff710acdd8417376b88adf40f68171f7ec7): platform: chip-8-database "xochip", chip8Archive "schip"
- Eaty The Alien (fcaa793332a83c93f4ed79f5ffbc8403c8b8aea0): platform: chip-8-database "xochip", chip8Archive "schip"
- Grad School Simulator 2014 (9797a7eaf1e80ec19c085c60bb37991420f54678): platform: chip-8-database "xochip", chip8Archive "schip"
- Octojam 1 Title (f26993a4afd5cda2fea19935773fd3db54866623): platform: chip-8-database "superchip,xochip", chip8Archive "chip8"
- Octovore (74936ffb0db233c722f5a39932d75240b6437a72): platform: chip-8-database "xochip", chip8Archive "schip"
- Piper (7da3eba52a8d8025ddf14ee40d28f151585529a0): platform: chip-8-database "superchip,xochip", chip8Archive "chip8"
- Sub-Terr8nia (64536d549c986e9edf25de9fa89db60d2ade85c0): platform: chip-8-database "xochip", chip8Archive "schip"
