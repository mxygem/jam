package library

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"

	"github.com/mxygem/jam/internal/chart"
)

func TestWriteCSV(t *testing.T) {
	a := &chart.Song{Dir: `E:\charts\a`, Name: "<color=red>Burn</color>", Artist: "Band, The", Album: "LP", Year: "1999", LengthMs: 61400}
	b := &chart.Song{Dir: `E:\charts\b`, Name: "Quiet \"One\"", Artist: "Café"}
	c := &chart.Song{Dir: `E:\charts\c`, Name: "Hour", LengthMs: 3_725_000}
	infos := map[*chart.Song]*Info{
		a: {Lyrics: true, Parts: []Part{{Inst: chart.Drums, Mode: "pro"}, {Inst: chart.Guitar}}},
		b: {LengthMs: 90_000, Parts: []Part{{Inst: chart.Bass}}},
	}
	var buf bytes.Buffer
	if err := WriteCSV(&buf, []*chart.Song{a, b, c}, func(s *chart.Song) *Info { return infos[s] }); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.HasPrefix(out, "\ufeff") {
		t.Fatalf("no byte order mark: %q", out[:10])
	}
	recs, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(out, "\ufeff"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		ExportColumns,
		{"Band, The", "Burn", "LP", "1999", "", "", "1:01", "Guitar, Drums (pro)", "Yes", `E:\charts\a`},
		{"Café", `Quiet "One"`, "", "", "", "", "1:30", "Bass", "No", `E:\charts\b`},
		{"", "Hour", "", "", "", "", "1:02:05", "", "", `E:\charts\c`},
	}
	if len(recs) != len(want) {
		t.Fatalf("got %d rows, want %d: %q", len(recs), len(want), recs)
	}
	for i := range want {
		if strings.Join(recs[i], "|") != strings.Join(want[i], "|") {
			t.Errorf("row %d:\n got %q\nwant %q", i, recs[i], want[i])
		}
	}
}
