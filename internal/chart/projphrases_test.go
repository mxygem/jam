package chart

import (
	"reflect"
	"testing"
)

func TestProjectPhrasesRoundTripThroughSave(t *testing.T) {
	dir := newTestSongDir(t)
	key := TrackKey{Guitar, Expert}
	c := loadTestSong(t, dir)
	notes := c.ProjectNotes(key)
	want := ProjPhrases{
		StarPower: []ProjSpan{{Start: 0, End: 384}},
		Solos:     []ProjSpan{{Start: 384, End: 576}},
	}
	tracks, err := LoadProjectTracks(dir)
	if err != nil {
		t.Fatal(err)
	}
	pt := ProjTrack{Instrument: "guitar", Difficulty: "expert", Resolution: c.Resolution, Notes: notes, Phrases: &want}
	if err := SaveProjectTracks(dir, SetProjectTrack(tracks, key, pt)); err != nil {
		t.Fatal(err)
	}
	c2 := loadTestSong(t, dir)
	if got := c2.ProjectPhrases(key); !reflect.DeepEqual(got.StarPower, want.StarPower) || !reflect.DeepEqual(got.Solos, want.Solos) {
		t.Errorf("phrases changed on round trip:\n got %+v\nwant %+v", got, want)
	}
}

func TestProjectPhrasesAbsentKeepsChartPhrases(t *testing.T) {
	dir := newTestSongDir(t)
	key := TrackKey{Guitar, Expert}
	c := loadTestSong(t, dir)
	tracks, _ := LoadProjectTracks(dir)
	pt := ProjTrack{Instrument: "guitar", Difficulty: "expert", Resolution: c.Resolution, Notes: c.ProjectNotes(key)}
	if err := SaveProjectTracks(dir, SetProjectTrack(tracks, key, pt)); err != nil {
		t.Fatal(err)
	}
	// The chart's own star power (S 2 384 at tick 384) stays when the project
	// part has no phrases block.
	got := loadTestSong(t, dir).ProjectPhrases(key)
	if !reflect.DeepEqual(got.StarPower, []ProjSpan{{Start: 384, End: 768}}) || len(got.Solos) != 0 {
		t.Errorf("chart phrases should be kept, got %+v", got)
	}
}

func TestProjectSectionsReplaceChartSections(t *testing.T) {
	dir := newTestSongDir(t)
	loadTestSong(t, dir)
	in := []ProjSection{{Tick: 384, Name: "Chorus"}, {Tick: 0, Name: "Intro"}, {Tick: 0, Name: "Start"}, {Tick: 96, Name: ""}}
	if err := SaveProjectSections(dir, in); err != nil {
		t.Fatal(err)
	}
	c := loadTestSong(t, dir)
	if len(c.Sections) != 2 {
		t.Fatalf("want 2 sections, got %+v", c.Sections)
	}
	if c.Sections[0].Name != "Start" || c.Sections[0].Tick != 0 || c.Sections[1].Name != "Chorus" {
		t.Errorf("sections not sorted/deduped: %+v", c.Sections)
	}
	// 120 BPM, 192 ticks per beat: tick 384 is two beats in, one second.
	if got := c.Sections[1].Time; got < 0.99 || got > 1.01 {
		t.Errorf("chorus time = %v, want about 1.0", got)
	}
}
