package app

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mxygem/jam/internal/chart"
	"github.com/mxygem/jam/internal/config"
)

// Exporting writes only the songs the list shows (here: the drums filter,
// sorted by title), in list order, and never overwrites an earlier export.
func TestExportShownSongs(t *testing.T) {
	songs, x := defaultLib(t)
	set := config.Browse{Sort: "title", Filter: config.Filter{Enabled: true, Instruments: []string{"drums"}, InstMode: "all"}}
	ctx := &browseCtx{index: x, inst: chart.Guitar, scale: "fretwork", now: time.Now()}
	s := &SongSelect{rows: newBrowser().buildRows(songs, set, ctx)}

	dir := t.TempDir()
	now := time.Date(2026, 12, 9, 2, 29, 0, 0, time.Local)
	path, err := exportSongs(dir, now, s.shownSongs(), x)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "Song list 2026-12-09 0229.csv" {
		t.Fatalf("file name %q", filepath.Base(path))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	recs, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(data), "\xef\xbb\xbf"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, r := range recs[1:] {
		names = append(names, r[1]+" ["+r[7]+"]")
	}
	if got := strings.Join(names, "; "); got != "Neon [Guitar, Bass, Drums]; Untitled [Drums]" {
		t.Fatalf("exported %q", got)
	}
	if recs[1][5] != "gem" {
		t.Errorf("charter not plain text: %q", recs[1][5])
	}

	again, err := exportSongs(dir, now, s.shownSongs(), x)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(again) != "Song list 2026-12-09 0229 (2).csv" {
		t.Fatalf("second export %q", filepath.Base(again))
	}
}
