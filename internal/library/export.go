package library

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"github.com/mxygem/jam/internal/chart"
	"github.com/mxygem/jam/internal/rich"
)

// ExportColumns are the header row of an exported song list.
var ExportColumns = []string{"Artist", "Song", "Album", "Year", "Genre", "Charter", "Length", "Parts", "Lyrics", "Folder"}

// WriteCSV writes songs, in the order given, as a CSV a spreadsheet opens
// cleanly: a UTF-8 byte order mark first (so Excel reads accents), rich text
// tags stripped. info looks up what the library index knows about a song;
// it may return nil (not indexed yet), which leaves the parts and lyrics
// columns empty.
func WriteCSV(w io.Writer, songs []*chart.Song, info func(*chart.Song) *Info) error {
	if _, err := io.WriteString(w, "\xef\xbb\xbf"); err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	cw.UseCRLF = true
	if err := cw.Write(ExportColumns); err != nil {
		return err
	}
	for _, s := range songs {
		var in *Info
		if info != nil {
			in = info(s)
		}
		length := s.LengthMs
		if length <= 0 && in != nil {
			length = in.LengthMs
		}
		parts, lyrics := "", ""
		if in != nil && in.Err == "" {
			parts = partList(in)
			lyrics = "No"
			if in.Lyrics {
				lyrics = "Yes"
			}
		}
		rec := []string{
			rich.Plain(s.Artist), rich.Plain(s.Name), rich.Plain(s.Album), rich.Plain(s.Year),
			rich.Plain(s.Genre), rich.Plain(s.Charter), clockTime(length), parts, lyrics, s.Dir,
		}
		if err := cw.Write(rec); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// partList names a song's parts in display order: "Guitar, Bass, Drums (pro)".
func partList(in *Info) string {
	var names []string
	for _, inst := range chart.Instruments() {
		p := in.Part(inst)
		if p == nil {
			continue
		}
		n := inst.Title()
		if p.Mode != "" {
			n += " (" + p.Mode + ")"
		}
		names = append(names, n)
	}
	return strings.Join(names, ", ")
}

// clockTime formats milliseconds as m:ss (h:mm:ss past an hour); empty for 0.
func clockTime(ms int64) string {
	if ms <= 0 {
		return ""
	}
	sec := (ms + 500) / 1000
	if sec >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", sec/3600, sec/60%60, sec%60)
	}
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}
