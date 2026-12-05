package main

import (
	"crypto/sha1" //nolint:gosec // G505: SHA-1 identifies ROMs, as in chip-8-database; not for security
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"sort"
	"strings"

	"github.com/rbscholtus/chippie/internal/catalogue"
)

// archive is one ROM collection that catalogue-gen hashes.
type archive struct {
	id      string // source id in sources.json
	info    catalogue.SourceInfo
	repo    string // GitHub owner/name
	ref     string // branch or tag to follow with -update-pins
	include func(file string) bool
}

// archives are the collections in DESIGN §9.1 that browsers can download
// from (GitHub raw, CORS *). Zophar's packs and David Winter's page aren't:
// the ROMs only found there are hosted by Chippie; see hostedArchive.
var archives = []archive{ //nolint:gochecknoglobals // read-only configuration
	{
		id: "chip8archive",
		info: catalogue.SourceInfo{
			Name: "chip8Archive", License: "CC0-1.0", Home: "https://johnearnest.github.io/chip8Archive/",
		},
		repo: "JohnEarnest/chip8Archive", ref: master,
		include: func(f string) bool { return strings.HasPrefix(f, "roms/") },
	},
	{
		id:   "kripod",
		info: catalogue.SourceInfo{Name: "kripod/chip8-roms", Home: "https://github.com/kripod/chip8-roms"},
		repo: "kripod/chip8-roms", ref: master,
		include: func(f string) bool {
			ext := strings.ToLower(path.Ext(f))

			return strings.Contains(f, "/") && ext != ".txt" && ext != ".md" && !strings.HasPrefix(path.Base(f), ".")
		},
	},
	{
		id: "timendus",
		info: catalogue.SourceInfo{
			Name: "Timendus CHIP-8 test suite", License: gpl3, Home: "https://github.com/Timendus/chip8-test-suite",
		},
		repo: "Timendus/chip8-test-suite", ref: "v4.2",
		include: func(f string) bool { return strings.HasPrefix(f, "bin/") && strings.HasSuffix(f, ".ch8") },
	},
	{
		id: "mattmikolay",
		info: catalogue.SourceInfo{
			Name: "Matthew Mikolay's CHIP-8 programs", License: "MIT", Home: "https://github.com/mattmikolay/chip-8",
		},
		repo: "mattmikolay/chip-8", ref: master,
		include: func(f string) bool { return strings.HasSuffix(f, ".ch8") },
	},
	{
		id: "3dvipermaze",
		info: catalogue.SourceInfo{
			Name: "3D Viper Maze (Timendus)", License: gpl3, Home: "https://github.com/Timendus/3d-viper-maze",
		},
		repo: "Timendus/3d-viper-maze", ref: mainBranch,
		include: func(f string) bool { return f == "3dvipermaze.ch8" },
	},
	{
		id: "3dviprmaze",
		info: catalogue.SourceInfo{
			Name: "3D VIP'r Maze (Timendus)", License: gpl3, Home: "https://github.com/Timendus/3d-vipr-maze",
		},
		repo: "Timendus/3d-vipr-maze", ref: mainBranch,
		include: func(f string) bool { return strings.HasPrefix(f, "bin/") && strings.HasSuffix(f, ".ch8") },
	},
	{
		// TEMPORARY: Chippie's copy of octojam-itch's ROMs (below), which
		// its owner sent while his repository is private. Pinned to the
		// commit that added them, so -update-pins never moves it. Listed
		// first so the app tries it first. Remove it, and the folder, once
		// octojam-itch is back (DESIGN §9.1).
		id: "octojam-chippie",
		info: catalogue.SourceInfo{
			Name: "Octojam games from itch.io (extracted by maxisimonazzi; temporary copy hosted by Chippie)",
			Home: "https://github.com/rbscholtus/chippie/tree/main/third_party/octojam-itch",
		},
		repo: "rbscholtus/chippie", ref: "67d026f00f98557822dea0dd15ac7eaa4e186dcd",
		include: func(f string) bool {
			return strings.HasPrefix(f, "third_party/octojam-itch/") && strings.HasSuffix(f, ".ch8")
		},
	},
	{
		// Octojam 6-10 entries, extracted from their itch.io pages (which
		// browsers can't download from). No licence: each game's belongs
		// to its author. We only link, as with kripod. Private since
		// 2026-11-24, so catalogue-gen keeps its last entries (a fallback
		// after octojam-chippie) until it's public again.
		id: "octojam-itch",
		info: catalogue.SourceInfo{
			Name: "Octojam games from itch.io (via maxisimonazzi/chip8-emulator)",
			Home: "https://github.com/maxisimonazzi/chip8-emulator/tree/main/roms/octojam",
		},
		repo: "maxisimonazzi/chip8-emulator", ref: mainBranch,
		include: func(f string) bool { return strings.HasPrefix(f, "roms/octojam/") && strings.HasSuffix(f, ".ch8") },
	},
	{
		// Revival Studios' whole Chip-8 Program Pack (RS-C8000, 2011), as
		// 00SChip8 ships it; kripod has only its CHIP-8 half, not the
		// SuperChip games and demos. The repository's MIT licence is for
		// the emulator: each game belongs to its author, and the pack may be
		// "freely distributed in its original form". We only link, as with
		// kripod.
		id: "00schip8",
		info: catalogue.SourceInfo{
			Name: "Revival Studios' Chip-8 Program Pack (via 00laboratories/00SChip8)",
			Home: "https://github.com/00laboratories/00SChip8/tree/master/games",
		},
		repo: "00laboratories/00SChip8", ref: master,
		include: func(f string) bool {
			ext := strings.ToLower(path.Ext(f))

			return strings.HasPrefix(f, "games/") && (ext == ".ch8" || ext == ".c8" || ext == ".c8x")
		},
	},
	{
		id: "alieninv8sion",
		info: catalogue.SourceInfo{
			Name: "Alien-Inv8sion (Timendus)", License: gpl3, Home: "https://github.com/Timendus/alien-inv8sion",
		},
		repo: "Timendus/alien-inv8sion", ref: mainBranch,
		include: func(f string) bool { return f == "bin/alien-inv8sion.ch8" },
	},
}

// hostedArchive is web/hosted-roms: ROMs Chippie serves beside the app, at
// relative URLs, because browsers can't download them anywhere else (Zophar's
// packs and David Winter's page; see its README.md for each file's origin).
// Only the ROMs count, not the notes and attribution next to them, which have
// file extensions.
var hostedArchive = archive{ //nolint:gochecknoglobals // read-only configuration
	id: catalogue.HostedSource,
	info: catalogue.SourceInfo{
		Name: "Hosted by Chippie (from Zophar and David Winter)",
		Home: "https://github.com/rbscholtus/chippie/tree/main/web/hosted-roms",
	},
	include: func(f string) bool { return path.Ext(f) == "" },
}

// hostedURLPrefix is where build.sh puts the hosted ROMs, relative to the app.
const hostedURLPrefix = "roms/hosted/"

// locationURL is where a file of an archive can be downloaded.
// addLocation adds loc to a ROM's locations, which the app tries in order.
// Chippie's own copy goes first: it's served next to the app, so it works
// whenever the app does. Others go last, in the order of archives.
func addLocation(locs []catalogue.Location, loc catalogue.Location) []catalogue.Location {
	if loc.Source == catalogue.HostedSource {
		return append([]catalogue.Location{loc}, locs...)
	}

	return append(locs, loc)
}

func locationURL(t tree, file string) string {
	if t.archive.id == catalogue.HostedSource {
		return hostedURLPrefix + url.PathEscape(file)
	}

	return rawURL(t.archive.repo, t.commit, file)
}

// rawURL is a file's GitHub raw URL, pinned to a commit.
func rawURL(repo, commit, file string) string {
	parts := strings.Split(file, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}

	return "https://raw.githubusercontent.com/" + repo + "/" + commit + "/" + strings.Join(parts, "/")
}

// tree is the files of one archive at a commit, by path inside the repo.
// If the repository is gone, there are no files: kept holds the archive's
// URLs from the previous sources.json instead, by SHA-1.
type tree struct {
	archive archive
	commit  string
	files   map[string][]byte
	gone    bool
	kept    map[string]string
}

// sourceStats is one row of the coverage report.
type sourceStats struct {
	name    string
	unique  int
	inDB    int
	missing []string // files whose hash isn't in the database
	gone    bool     // counts are of the kept entries, not the files
}

// result is everything generate produces (and, set by run, the upstream
// counts and the overlay's status).
type result struct {
	upstream      counts
	overlay       []catalogue.OverlayStatus
	sources       catalogue.Sources
	stats         []sourceStats
	archiveHashes map[string]string // chip8Archive id → SHA-1
	allUnique     int
	allInDB       int
}

func sha1Hex(b []byte) string {
	sum := sha1.Sum(b) //nolint:gosec // G401: see import

	return hex.EncodeToString(sum[:])
}

// generate hashes every ROM, matches it against the database, and builds
// the sources manifest and coverage numbers. It does no I/O.
func generate(db *catalogue.DB, trees []tree, generated string) result {
	res := result{
		sources: catalogue.Sources{
			Version: catalogue.SourcesVersion, Generated: generated,
			Sources: map[string]catalogue.SourceInfo{}, ROMs: map[string][]catalogue.Location{},
		},
		archiveHashes: map[string]string{},
	}

	all := map[string]bool{}

	for _, t := range trees {
		res.sources.Sources[t.archive.id] = t.archive.info

		if t.gone {
			res.stats = append(res.stats, keep(db, t, &res.sources, all))
		} else {
			res.stats = append(res.stats, hashTree(db, t, &res, all))
		}
	}

	res.allUnique = len(all)

	for h := range all {
		if _, ok := db.ROM(h); ok {
			res.allInDB++
		}
	}

	return res
}

// hashTree hashes an archive's ROMs and adds the database's to the
// manifest, and every hash to all.
func hashTree(db *catalogue.DB, t tree, res *result, all map[string]bool) sourceStats {
	st := sourceStats{name: t.archive.info.Name}
	seen := map[string]bool{}

	for _, file := range sortedKeys(t.files) {
		if !t.archive.include(file) {
			continue
		}

		hash := sha1Hex(t.files[file])
		if t.archive.id == "chip8archive" {
			res.archiveHashes[strings.TrimSuffix(path.Base(file), path.Ext(file))] = hash
		}

		if seen[hash] {
			continue
		}

		seen[hash] = true
		all[hash] = true
		st.unique++

		if _, ok := db.ROM(hash); !ok {
			st.missing = append(st.missing, file)

			continue
		}

		st.inDB++

		res.sources.ROMs[hash] = addLocation(res.sources.ROMs[hash],
			catalogue.Location{Source: t.archive.id, URL: locationURL(t, file)})
	}

	return st
}

// keep adds a gone archive's kept locations to sources, for the ROMs the
// database still has. The others are listed as missing, by URL.
func keep(db *catalogue.DB, t tree, sources *catalogue.Sources, all map[string]bool) sourceStats {
	st := sourceStats{name: t.archive.info.Name, gone: true}

	for _, hash := range sortedKeys(t.kept) {
		all[hash] = true
		st.unique++

		if _, ok := db.ROM(hash); !ok {
			st.missing = append(st.missing, t.kept[hash])

			continue
		}

		st.inDB++
		sources.ROMs[hash] = addLocation(sources.ROMs[hash], catalogue.Location{Source: t.archive.id, URL: t.kept[hash]})
	}

	return st
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	return keys
}

// report renders the coverage report as Markdown (DESIGN §9.1).
func report(res result, db *catalogue.DB, conflicts []catalogue.Conflict) string {
	var b strings.Builder

	fmt.Fprintf(&b, "# ROM coverage\n\nGenerated %s by `cmd/catalogue-gen`.\n\n", res.sources.Generated)
	fmt.Fprintf(&b, "chip-8-database: %d programs, %d ROMs.\n\n", res.upstream.programs, res.upstream.roms)
	writeSourceTable(&b, res)
	fmt.Fprintf(&b, "\nDownloadable ROMs in the manifest: %d of %d in the database and Chippie's overlay.\n",
		len(res.sources.ROMs), db.ROMCount())

	b.WriteString("\n## Chippie's overlay (pending upstream)\n\n")
	b.WriteString("Additions and corrections in `assets/catalogue/overlay.json`. `catalogue-gen` deletes the " +
		"\"done\" ones (upstream has them) from it as it writes this report.\n\n")

	if len(res.overlay) == 0 {
		b.WriteString("Empty.\n")
	}

	for _, s := range res.overlay {
		state := "waiting for " + s.Upstream
		if s.Upstream == "pending" {
			state = "not yet proposed upstream"
		}

		if s.Done {
			state = "**done: upstream has it, deleted from the overlay** (" + s.Upstream + ")"
		}

		fmt.Fprintf(&b, "- %s: %s\n", s.What, state)
	}

	b.WriteString("\n## Not in chip-8-database\n\n")

	for _, s := range res.stats {
		for _, m := range s.missing {
			fmt.Fprintf(&b, "- %s: `%s`\n", s.name, m)
		}
	}

	b.WriteString("\n## chip8Archive vs chip-8-database\n\n")
	b.WriteString("The database wins; these are candidates for upstream fixes.\n\n")

	if len(conflicts) == 0 {
		b.WriteString("None.\n")
	}

	for _, c := range conflicts {
		fmt.Fprintf(&b, "- %s\n", c)
	}

	return b.String()
}

// writeSourceTable writes the report's table of sources, and a note if any
// is gone.
func writeSourceTable(b *strings.Builder, res result) {
	b.WriteString("| Source | Unique ROMs | In database | Missing |\n|---|---|---|---|\n")

	gone := false

	for _, s := range res.stats {
		name := s.name
		if s.gone {
			name += " **(gone†)**"
			gone = true
		}

		fmt.Fprintf(b, "| %s | %d | %d | %d |\n", name, s.unique, s.inDB, len(s.missing))
	}

	fmt.Fprintf(b, "| **All combined** | **%d** | **%d** | **%d** |\n",
		res.allUnique, res.allInDB, res.allUnique-res.allInDB)

	if gone {
		b.WriteString("\n† The repository returns 404, so its ROMs couldn't be downloaded and hashed. " +
			"These are the entries kept from the previous `sources.json`; its ROMs that aren't in " +
			"chip-8-database aren't known any more.\n")
	}
}

// jsonMarshal encodes the manifest as written to sources.json.
func jsonMarshal(s catalogue.Sources) ([]byte, error) {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode sources: %w", err)
	}

	return append(data, '\n'), nil
}
