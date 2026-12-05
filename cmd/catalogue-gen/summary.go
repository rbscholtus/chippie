package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rbscholtus/chippie/internal/catalogue"
)

// counts are a snapshot's headline numbers, compared in the refresh summary.
type counts struct {
	programs, roms, downloadable, conflicts int
}

// snapshotState is what the summary compares: the numbers and the pins.
type snapshotState struct {
	counts       counts
	pins         map[string]string
	overlayDone  []string // overlay entries upstream now has, deleted by this refresh
	overlayLinks []string // their upstream PRs and issues
	unreachable  []string // ROM archives whose repository is gone
}

// readState reads the snapshot in dir as it is before a refresh. ok is
// false if it is missing or doesn't parse, as on a first run.
func readState(dir string) (snapshotState, bool) {
	read := func(name string) []byte {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil
		}

		return data
	}

	db, err := catalogue.Parse(catalogue.Files{
		Platforms: read("platforms.json"), Quirks: read("quirks.json"),
		Programs: read(programsFile), Hashes: read("sha1-hashes.json"),
	})
	if err != nil {
		return snapshotState{}, false
	}

	conflicts, err := db.MergeArchive(read("chip8archive-programs.json"), read("chip8archive-hashes.json"))
	if err != nil {
		return snapshotState{}, false
	}

	sources, err := catalogue.ParseSources(read("sources.json"))
	if err != nil {
		return snapshotState{}, false
	}

	pins, err := readPins(filepath.Join(dir, "pins.json"))
	if err != nil {
		return snapshotState{}, false
	}

	return snapshotState{
		counts: counts{
			programs: len(db.Programs), roms: db.ROMCount(),
			downloadable: len(sources.ROMs), conflicts: len(conflicts),
		},
		pins: pins,
	}, true
}

// summary renders the before/after comparison as Markdown, for the
// workflow's run page and the refresh PR. hadBefore is false when there was
// no readable snapshot to compare with.
func summary(before snapshotState, hadBefore bool, after snapshotState) string {
	var b strings.Builder

	b.WriteString("## Catalogue refresh\n\n| | Before | After | Change |\n|---|---|---|---|\n")

	for _, row := range []struct {
		name          string
		before, after int
	}{
		{"Programs in chip-8-database", before.counts.programs, after.counts.programs},
		{"ROMs in chip-8-database", before.counts.roms, after.counts.roms},
		{"Downloadable ROMs", before.counts.downloadable, after.counts.downloadable},
		{"chip8Archive conflicts", before.counts.conflicts, after.counts.conflicts},
	} {
		if !hadBefore {
			fmt.Fprintf(&b, "| %s | – | %d | |\n", row.name, row.after)

			continue
		}

		change := ""
		if d := row.after - row.before; d != 0 {
			change = fmt.Sprintf("%+d", d)
		}

		fmt.Fprintf(&b, "| %s | %d | %d | %s |\n", row.name, row.before, row.after, change)
	}

	b.WriteString("\n| Repository | Before | After |\n|---|---|---|\n")

	repos := make([]string, 0, len(after.pins))
	for r := range after.pins {
		repos = append(repos, r)
	}

	sort.Strings(repos)

	for _, r := range repos {
		old, now := short(before.pins[r]), short(after.pins[r])
		if old == now {
			now = "unchanged"
		}

		if old == "" {
			old = "–"
		}

		fmt.Fprintf(&b, "| %s | %s | %s |\n", r, old, now)
	}

	writeUnreachable(&b, after)
	writeOverlayDone(&b, after)

	return b.String()
}

// writeUnreachable lists the ROM archives whose repository is gone. The
// refresh workflow looks for its heading to raise a warning.
func writeUnreachable(b *strings.Builder, after snapshotState) {
	if len(after.unreachable) == 0 {
		return
	}

	b.WriteString("\n" + unreachableHeading + "\n\n")

	for _, u := range after.unreachable {
		fmt.Fprintf(b, "- %s\n", u)
	}

	b.WriteString("\nIts ROMs still link to the pinned commit, which no longer downloads unless a player " +
		"has it cached. Point the source at a new home, or remove it, in `cmd/catalogue-gen`.\n")
}

// unreachableHeading starts the summary's list of gone repositories.
const unreachableHeading = "**Unreachable (404), so kept from the previous snapshot:**"

// short is a commit's 7-character abbreviation.
func short(commit string) string {
	if len(commit) > 7 {
		return commit[:7]
	}

	return commit
}

// writeOverlayDone lists the overlay entries this refresh deleted, and the
// manual step they leave.
func writeOverlayDone(b *strings.Builder, after snapshotState) {
	if len(after.overlayDone) == 0 {
		return
	}

	b.WriteString("\n**Upstream now has these overlay entries, so this refresh deleted them from " +
		"`assets/catalogue/overlay.json`:**\n\n")

	for _, d := range after.overlayDone {
		fmt.Fprintf(b, "- %s\n", d)
	}

	b.WriteString("\n**Manual step before merging:** in `docs/upstream/README.md`, mark these as merged " +
		"(and update the drafts' status lines):\n\n")

	for _, l := range after.overlayLinks {
		fmt.Fprintf(b, "- %s\n", l)
	}
}
