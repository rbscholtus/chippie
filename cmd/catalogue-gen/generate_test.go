package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"strings"
	"testing"

	"github.com/rbscholtus/chippie/internal/catalogue"
)

func testDB(t *testing.T, hashes ...string) *catalogue.DB {
	t.Helper()

	roms := make([]string, 0, len(hashes))

	idx := make([]string, 0, len(hashes))
	for _, h := range hashes {
		roms = append(roms, `"`+h+`":{"platforms":["modernChip8"]}`)
		idx = append(idx, `"`+h+`":0`)
	}

	db, err := catalogue.Parse(catalogue.Files{
		Platforms: []byte(`[{"id":"modernChip8","defaultTickrate":12,"quirks":{}}]`),
		Quirks: []byte(`[{"id":"shift"},{"id":"memoryIncrementByX"},{"id":"memoryLeaveIUnchanged"},` +
			`{"id":"wrap"},{"id":"jump"},{"id":"vblank"},{"id":"logic"}]`),
		Programs: []byte(`[{"title":"A","roms":{` + strings.Join(roms, ",") + `}}]`),
		Hashes:   []byte(`{` + strings.Join(idx, ",") + `}`),
	})
	if err != nil {
		t.Fatal(err)
	}

	return db
}

func TestGenerate(t *testing.T) {
	t.Parallel()

	known, unknown := []byte("known ROM"), []byte("unknown ROM")
	db := testDB(t, sha1Hex(known))

	trees := []tree{
		{
			archive: archives[0], // chip8Archive: roms/ only
			commit:  "c1",
			files: map[string][]byte{
				"roms/good.ch8":  known,
				"roms/other.ch8": unknown,
				"src/good.8o":    []byte("source, not a ROM"),
			},
		},
		{
			archive: archives[1], // kripod: files in subdirectories, not .txt
			commit:  "c2",
			files: map[string][]byte{
				"games/Good Game [Author].ch8": known,
				"games/Good Game.txt":          []byte("notes"),
				"LICENSE":                      []byte("licence text"),
			},
		},
	}

	res := generate(db, trees, "2026-11-09T00:00:00Z")

	locs := res.sources.ROMs[sha1Hex(known)]
	if len(locs) != 2 {
		t.Fatalf("known ROM has %d locations, want 2: %+v", len(locs), locs)
	}

	wantURL := "https://raw.githubusercontent.com/kripod/chip8-roms/c2/games/Good%20Game%20%5BAuthor%5D.ch8"
	if locs[1].URL != wantURL {
		t.Errorf("kripod URL %q, want %q", locs[1].URL, wantURL)
	}

	if _, ok := res.sources.ROMs[sha1Hex(unknown)]; ok {
		t.Error("a ROM that isn't in the database is in the manifest")
	}

	if res.archiveHashes["good"] != sha1Hex(known) || res.archiveHashes["other"] != sha1Hex(unknown) {
		t.Errorf("archive hashes %v", res.archiveHashes)
	}

	if res.stats[0].unique != 2 || res.stats[0].inDB != 1 || res.stats[1].unique != 1 {
		t.Errorf("stats %+v", res.stats)
	}

	if res.allUnique != 2 || res.allInDB != 1 {
		t.Errorf("combined %d/%d, want 2/1", res.allUnique, res.allInDB)
	}

	// The manifest it writes is one the app accepts.
	out := res.sources

	data, err := jsonMarshal(out)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := catalogue.ParseSources(data); err != nil {
		t.Errorf("generated manifest doesn't parse: %v", err)
	}

	md := report(res, db, []catalogue.Conflict{{Title: "A", Field: "tickrate", DB: "1", Archive: "2"}})
	for _, want := range []string{"| chip8Archive | 2 | 1 | 1 |", "roms/other.ch8", "tickrate"} {
		if !strings.Contains(md, want) {
			t.Errorf("report lacks %q:\n%s", want, md)
		}
	}
}

func TestUntar(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)

	for name, body := range map[string]string{
		"repo-abc/roms/a.ch8": "AAAA",
		"repo-abc/README.md":  "readme",
		"repo-abc/big.ch8":    strings.Repeat("x", maxROMFile+1),
	} {
		hdr := &tar.Header{Name: name, Mode: 0o600, Size: int64(len(body)), Typeflag: tar.TypeReg}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}

		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}

	if err := tw.WriteHeader(&tar.Header{Name: "repo-abc/roms/", Typeflag: tar.TypeDir}); err != nil {
		t.Fatal(err)
	}

	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}

	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	files, err := untar(buf.Bytes(), func(n string) bool { return strings.HasSuffix(n, ".ch8") })
	if err != nil {
		t.Fatal(err)
	}

	if len(files) != 1 || string(files["roms/a.ch8"]) != "AAAA" {
		t.Errorf("files = %v, want only roms/a.ch8 (oversized files skipped)", keys(files))
	}

	if _, err := untar([]byte("not gzip"), nil); !errors.Is(err, errBadTarball) {
		t.Errorf("bad data: err=%v", err)
	}
}

func keys(m map[string][]byte) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}

	return out
}

func TestGenerateHostedROMs(t *testing.T) {
	t.Parallel()

	rom := []byte("hosted ROM")
	db := testDB(t, sha1Hex(rom))

	res := generate(db, []tree{{
		archive: hostedArchive,
		files:   map[string][]byte{"SPACE FIG": rom, "SPACE FIG.DOC": []byte("notes"), "README.md": []byte("credit")},
	}}, "2026-11-09T00:00:00Z")

	locs := res.sources.ROMs[sha1Hex(rom)]
	if len(locs) != 1 || locs[0].Source != catalogue.HostedSource || locs[0].URL != "roms/hosted/SPACE%20FIG" {
		t.Errorf("locations %+v", locs)
	}

	if res.stats[0].unique != 1 || len(res.stats[0].missing) != 0 {
		t.Errorf("notes counted as ROMs: %+v", res.stats[0])
	}
}

// A ROM Chippie hosts that a GitHub archive has too (the Revival pack in
// 00SChip8 holds most of them) keeps Chippie's copy first, and the archive
// second, as a fallback.
func TestHostedCopyComesFirst(t *testing.T) {
	t.Parallel()

	rom := []byte("hosted ROM")
	db := testDB(t, sha1Hex(rom))

	res := generate(db, []tree{
		{archive: archives[1], commit: "c2", files: map[string][]byte{"games/Space Fig.ch8": rom}},
		{archive: hostedArchive, files: map[string][]byte{"SPACEFIG": rom}},
	}, "2026-11-09T00:00:00Z")

	locs := res.sources.ROMs[sha1Hex(rom)]
	if len(locs) != 2 || locs[0].Source != catalogue.HostedSource || locs[1].Source != archives[1].id {
		t.Errorf("locations %+v, want the hosted copy, then %s", locs, archives[1].id)
	}
}

// Every hosted ROM must be in the committed manifest, or nobody can play it.
func TestHostedROMsAreInManifest(t *testing.T) {
	t.Parallel()

	files, err := readHosted("../../web/hosted-roms")
	if err != nil {
		t.Fatal(err)
	}

	cat, err := catalogue.LoadSnapshot()
	if err != nil {
		t.Fatal(err)
	}

	roms := 0

	for name, data := range files {
		if !hostedArchive.include(name) {
			continue
		}

		roms++

		found := false

		for _, l := range cat.Sources.URLs(sha1Hex(data)) {
			found = found || l.Source == catalogue.HostedSource
		}

		if !found {
			t.Errorf("%s isn't in sources.json; run go run ./cmd/catalogue-gen", name)
		}
	}

	if roms != 18 {
		t.Errorf("%d hosted ROMs, want 18", roms)
	}
}

// An archive whose repository is gone keeps its previous locations, in its
// place among the archives, for the ROMs the database still has.
func TestGenerateGoneArchive(t *testing.T) {
	t.Parallel()

	shared, only, dropped := []byte("shared ROM"), []byte("only in the gone archive"), []byte("dropped upstream")
	db := testDB(t, sha1Hex(shared), sha1Hex(only))

	previous := &catalogue.Sources{ROMs: map[string][]catalogue.Location{
		sha1Hex(shared):  {{Source: "kripod", URL: "old kripod URL"}, {Source: "octojam-itch", URL: "u1"}},
		sha1Hex(only):    {{Source: "octojam-itch", URL: "u2"}},
		sha1Hex(dropped): {{Source: "octojam-itch", URL: "u3"}},
	}}

	octojam := archiveByID(t, "octojam-itch")
	res := generate(db, []tree{
		{archive: octojam, commit: "c9", gone: true, kept: keptLocations(previous, octojam.id)},
		{archive: archives[1], commit: "c2", files: map[string][]byte{"games/Shared.ch8": shared}},
	}, "2026-12-03T00:00:00Z")

	locs := res.sources.ROMs[sha1Hex(shared)]
	if len(locs) != 2 || locs[0].URL != "u1" || locs[1].Source != "kripod" {
		t.Errorf("shared ROM locations %+v, want the kept URL, then kripod's", locs)
	}

	if locs := res.sources.ROMs[sha1Hex(only)]; len(locs) != 1 || locs[0].URL != "u2" {
		t.Errorf("kept ROM locations %+v, want u2", locs)
	}

	if _, ok := res.sources.ROMs[sha1Hex(dropped)]; ok {
		t.Error("a kept ROM the database no longer has is in the manifest")
	}

	st := res.stats[0]
	if !st.gone || st.unique != 3 || st.inDB != 2 || len(st.missing) != 1 || st.missing[0] != "u3" {
		t.Errorf("stats %+v, want gone, 3 unique, 2 in the database, u3 missing", st)
	}

	if r := report(res, db, nil); !strings.Contains(r, "(gone†)") || !strings.Contains(r, "† The repository returns 404") {
		t.Errorf("report doesn't mark the gone archive:\n%s", r)
	}

	if got := keptLocations(nil, octojam.id); len(got) != 0 {
		t.Errorf("keptLocations(nil) = %v, want empty", got)
	}
}

func archiveByID(t *testing.T, id string) archive {
	t.Helper()

	for _, a := range archives {
		if a.id == id {
			return a
		}
	}

	t.Fatalf("no archive %q", id)

	return archive{}
}
