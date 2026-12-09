package app

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/mxygem/jam/internal/chart"
	"github.com/mxygem/jam/internal/config"
	"github.com/mxygem/jam/internal/library"
	"github.com/mxygem/jam/internal/osopen"
)

// shownSongs lists the songs in the list as it is (filters, search and sort
// applied), top to bottom.
func (s *SongSelect) shownSongs() []*chart.Song {
	var out []*chart.Song
	for _, r := range s.rows {
		if r.song != nil {
			out = append(out, r.song)
		}
	}
	return out
}

func (s *SongSelect) songCount() int {
	n := 0
	for _, r := range s.rows {
		if r.song != nil {
			n++
		}
	}
	return n
}

// exportList saves the songs shown as a CSV in the exports folder and opens
// the folder.
func (s *SongSelect) exportList(a *App) {
	songs := s.shownSongs()
	if len(songs) == 0 {
		a.Toast("No songs to export: the list is empty.")
		return
	}
	path, err := exportSongs(config.ExportsDir(), time.Now(), songs, a.Index)
	if err != nil {
		a.Toast("Couldn't export the song list: " + err.Error())
		return
	}
	msg := fmt.Sprintf("Exported %s to %s", plural(len(songs), "song"), path)
	if _, _, running, _ := a.Index.Progress(); running {
		msg += " (the library is still being indexed, so some parts may be blank)"
	}
	a.Toast(msg)
	_ = osopen.Open(filepath.Dir(path))
}

// exportSongs writes songs to "Song list <date time>.csv" in dir.
func exportSongs(dir string, now time.Time, songs []*chart.Song, index *library.Index) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	base := "Song list " + now.Format("2006-01-02 1504")
	path := filepath.Join(dir, base+".csv")
	for i := 2; ; i++ {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			break
		}
		path = filepath.Join(dir, fmt.Sprintf("%s (%d).csv", base, i))
	}
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	w := bufio.NewWriter(f)
	var info func(*chart.Song) *library.Info
	if index != nil {
		info = index.Get
	}
	err = library.WriteCSV(w, songs, info)
	if err == nil {
		err = w.Flush()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(path)
		return "", err
	}
	return path, nil
}
