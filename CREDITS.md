# Credits

Chippie's own code is covered by [LICENSE](LICENSE). This file is about
everything else: the games, artwork, fonts and data that Chippie uses but
didn't write.

For each of them, it says where it came from and under which licence it may
be used. That includes:

- every file in `assets/`, such as the bundled games and the TV artwork;
- every file shipped next to the app, such as the test ROMs and the hosted ROMs;
- the ROMs kept in `third_party/`.

New assets must be added here too (CONTRIBUTING.md, "Assets").

## Bundled ROMs (`assets/roms/`, compiled into the app)

From [John Earnest's chip8Archive](https://github.com/JohnEarnest/chip8Archive),
commit `761e3ffc63f43e6a849e80714122feff2afca208`. The archive places
everything under **CC0 1.0** ("No Rights Reserved"). Platform and tick rate
come from [chip-8-database](https://github.com/chip-8/chip-8-database).

| File | Title | Author | SHA-1 |
|---|---|---|---|
| `glitchGhost.ch8` | Glitch Ghost | Jackie Kircher | `2cdcb3c29a5f013a991db5909ca8e18e27b3c42b` |
| `danm8ku.ch8` | Danm8ku | buffi | `ff6b8ac59bf281cd4b5ab6e161600b00f85a0265` |
| `turnover77.ch8` | Turnover '77 | "your name here" | `d03f27f85a1cf68465e0853cc0c4abee4a94a4e5` |
| `octopeg.ch8` | Octopeg | Chromatophore | `7a4a89870f2ab23c28024dd1c3dd52cf1af1ad00` |
| `redOctober.ch8` | Red October V | Kesha | `e14350d3b19443e5ad2848172bef9719a8680b01` |
| `anEveningToDieFor.ch8` | An Evening to Die For | John Earnest | `afd9fee7565c54970b6bd7758aa8aa7843dd2e86` |

**Chippie's own games**, built from source in [`games/`](games/) by
`scripts/build-games.sh`, also under **CC0 1.0** (`games/LICENSE`). Their
SHA-1 changes with every build; `assets/roms/bundled.json` has the current one.

| File | Title | Author | Source |
|---|---|---|---|
| `depot.ch8` | Depot | Barend Scholtus, Claude Opus 5.5 | `games/depot/depot.8o` |

## TV artwork (`assets/tv/<skin>/`, shipped separately, not compiled in)

**Licence: none needed; believed to be in the public domain.** The TV
artwork was AI-generated using Google Gemini and is free to use and
distribute. Because AI-generated images without substantial human
authorship lack copyright under US law (and in many other jurisdictions),
these images are believed to be in the public domain and are distributed
here without copyright restrictions. Chippie's BSD 3-Clause licence covers
its own code, not these images.

- **Google's terms** (as reviewed in November 2026): Google does not claim
  ownership of content generated with Gemini, and allows its use for
  personal and commercial purposes, subject to Google's Prohibited Use
  Policy. Using the images in this BSD 3-Clause project is consistent with
  that.
- **What was done to them** (`cmd/skin-gen`): cropping, scaling, masking,
  blurring (the backdrop), cutting the controls out, and on the walnut
  console erasing and redrawing the channel numbers. The crops leave out
  Gemini's visible sparkle mark; Google's invisible SynthID watermark
  remains in the pixels.

### Walnut console (`assets/tv/classic/`)

- **Generator:** Google Gemini image generation (the Gemini app), November
  2026, from the cabinet prompt in docs/tv-artwork.md. Master:
  `Gemini_Generated_Image_ixja8tixja8tixja.png` (2400×1792), kept outside the
  repository in `assets/source/`.
- **Made by `cmd/skin-gen`** from that master and `assets/tv/classic/recipe.json`: the
  cabinet cropped (which leaves out Gemini's visible sparkle mark), its edges
  faded into the background, and three sizes; the tube mask; and the control
  sprites cut out of the same image. The channel dial's printed numbers were
  garbled, so they are erased and redrawn in Go Medium (below).
- The separately generated knob, dial and switch images in `assets/source/`
  are not used.

### Portable (`assets/tv/portable/`)

- **Generator:** Google Gemini image generation (the Gemini app), November
  2026, from the portable prompt in docs/tv-artwork.md. Master:
  `Gemini_Generated_Image_j6ll0j6ll0j6ll0j.png` (2400×1792), kept outside the
  repository in `assets/source/`.
- **Made by `cmd/skin-gen`** from that master and
  `assets/tv/portable/recipe.json`, as above; the crop leaves out the sparkle
  mark. Its channel knob has no numbers, so none are drawn.

### Slim walnut (`assets/tv/slim/`)

- **Generator:** Google Gemini image generation (the Gemini app), November
  2026, from the slim prompt in docs/tv-artwork.md. Master:
  `Gemini_Generated_Image_56jp856jp856jp85.png` (2400×1792), kept outside the
  repository in `assets/source/`.
- **Made by `cmd/skin-gen`** from that master and
  `assets/tv/slim/recipe.json`, as above; the crop leaves out the sparkle
  mark. Its channel dial's tiny printed numbers were garbled, so they are
  erased and redrawn in Go Medium.

## Timendus CHIP-8 test suite (shipped separately, not compiled in)

The test ROMs from [Timendus/chip8-test-suite](https://github.com/Timendus/chip8-test-suite)
(tag `v4.2`) are licensed under **GPLv3**. They are not compiled into
`chippie.wasm`, so that the app, which is BSD-3, contains no GPLv3 files. The build copies them, unmodified, with the suite's `LICENSE`
and a link to its source, into `roms/test-suite/` next to the app, and the app
fetches them at runtime. Native builds read them from
`third_party/chip8-test-suite/bin/`.

## Hosted ROMs (`web/hosted-roms/`, shipped separately, not compiled in)

Chippie hosts 18 ROMs itself, unmodified, as files next to the app.

They come from two websites, listed below. Both only offer them inside zip
files, and neither allows other websites to download from them (no CORS).
So the app can't fetch these ROMs from those websites. When Chippie started
hosting them, no other source the app can download from had them.

Since 2026-11-23, 17 of them (all but KALEID) can also be downloaded from
[00laboratories/00SChip8](https://github.com/00laboratories/00SChip8), which
includes Revival Studios' Chip-8 Program Pack. The app still tries Chippie's
copies first, because they're served from the same place as the app, and
falls back to 00SChip8. KALEID is only available from Chippie.

The 18 ROMs:

- From [Zophar's Domain CHIP-8 public-domain packs](https://www.zophar.net/pdroms/chip8.html):
  ALIEN, ANT, BLINKY, CAR, FIELD, JOUST, PIPER, RACE, SPACEFIG, UBOAT, WORM3
  from the Super Chip Games Pack; KALEID from the Chip-8 Games Pack.
- From [David Winter's CHIP-8 page](https://www.pong-story.com/chip8/), offered
  there as freeware: MINES, SQUARE, MAZE (David Winter), DRAGON1, DRAGON2
  (David Nurser) and LOOPZ (Andreas Daumann).

Credit belongs to their authors. The build copies them, with `web/hosted-roms/README.md` and the
authors' `.DOC` notes, into `roms/hosted/` next to the app.

## Octojam games (`third_party/octojam-itch/`, temporary, not compiled in or shipped)

68 games from the Octojam 6–10 game jams (2019–2023) on itch.io, unmodified.
itch.io only offers them as Octo HTML exports, which browsers can't download
from (no CORS). Maxi ([maxisimonazzi](https://github.com/maxisimonazzi))
extracted the ROMs for [maxisimonazzi/chip8-emulator](https://github.com/maxisimonazzi/chip8-emulator).
That repository has been private since 2026-11-24, and he sent the ROMs so
that Chippie can keep playing them until it's public again. The games were
made with [Octo](https://github.com/JohnEarnest/Octo), John Earnest's CHIP-8
IDE, for the Octojam he runs.

They have **no licence**: each game belongs to its authors, who are listed
with each game's itch.io page in `third_party/octojam-itch/README.md`. These
copies aren't covered by Chippie's licence, and an author can ask for theirs
to be removed. The build doesn't copy them. The app downloads them from
GitHub at a pinned commit, like the archives below. This copy goes once
Maxi's repository is public again (ROADMAP, "The Octojam source is gone").

## Fonts

- **Go fonts** (`golang.org/x/image/font/gofont`), BSD 3-Clause, by the Go
  Authors and Bigelow & Holmes. Used for the picker and messages, and Go
  Medium for the channel dial's numbers (drawn into `assets/tv/classic/channel@*.png`).

## Game metadata (`assets/catalogue/snapshot/`, compiled in)

- **chip-8-database** JSON files: MIT, © 2023 The CHIP-8 database authors.
  Program descriptions are the original authors' text, republished in good
  faith with credit (see `assets/catalogue/snapshot/SNAPSHOT.md` for the
  full licence and the takedown note).
- **chip8Archive** `programs.json`: CC0 1.0.

ROMs in the library are not shipped: they are downloaded from their original
archives (chip8Archive, kripod/chip8-roms, the Timendus test suite, 3D maze
and Alien-Inv8sion repositories (GPL-3.0), Matthew Mikolay's chip-8
repository (MIT), Revival Studios' Chip-8 Program Pack as 00SChip8 ships it,
and the Octojam games that maxisimonazzi/chip8-emulator extracted from
itch.io; the pack's and the Octojam games carry no licence and belong to
their authors) at pinned commits and cached in the browser, apart from the
hosted ROMs above. While maxisimonazzi/chip8-emulator is private, the
Octojam games come from the temporary copy above.
