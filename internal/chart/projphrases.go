package chart

import (
	"encoding/json"
	"fmt"
	"sort"
)

// ProjSpan is a phrase range in ticks, as the chart builders read it. Star
// power covers Start up to, but not including, End. Solos and fills cover
// Start through End.
type ProjSpan struct {
	Start int64 `json:"start"`
	End   int64 `json:"end"`
}

// ProjPhrases are the phrases authored for one part: star power, solos and, for
// drums, fills (the stretch before a star power activation).
type ProjPhrases struct {
	StarPower []ProjSpan `json:"star_power"`
	Solos     []ProjSpan `json:"solos"`
	Fills     []ProjSpan `json:"fills,omitempty"`
}

func spansOf(list []Phrase) []ProjSpan {
	out := make([]ProjSpan, 0, len(list))
	for _, p := range list {
		out = append(out, ProjSpan{Start: p.StartTick, End: p.EndTick})
	}
	return out
}

// ProjectPhrases lists a part's phrases as authored data, in the chart's own
// resolution. A part the chart doesn't have has none.
func (c *Chart) ProjectPhrases(key TrackKey) ProjPhrases {
	t := c.Track(key.Inst, key.Diff)
	if t == nil {
		return ProjPhrases{StarPower: []ProjSpan{}, Solos: []ProjSpan{}}
	}
	ph := ProjPhrases{StarPower: spansOf(t.StarPower), Solos: spansOf(t.Solos)}
	if key.Inst.IsDrums() {
		ph.Fills = spansOf(t.Fills)
	}
	return ph
}

// addPhrases puts a part's phrases on a raw track before it is built. The
// project's own are used when given, with ticks in resolution res; otherwise
// the chart's phrases for the part are kept. Rolls always stay the chart's.
func addPhrases(c *Chart, rt *rawTrack, key TrackKey, ph *ProjPhrases, res int, drums bool) {
	old := c.Tracks[key]
	if ph != nil {
		scale := func(list []ProjSpan) []span {
			out := make([]span, 0, len(list))
			for _, p := range list {
				out = append(out, span{scaleTick(p.Start, res, c.Resolution), scaleTick(p.End, res, c.Resolution)})
			}
			return out
		}
		rt.starPower = append(rt.starPower, scale(ph.StarPower)...)
		rt.solos = append(rt.solos, scale(ph.Solos)...)
		if drums {
			rt.fills = append(rt.fills, scale(ph.Fills)...)
		}
	} else if old != nil {
		for _, p := range old.StarPower {
			rt.starPower = append(rt.starPower, span{p.StartTick, p.EndTick})
		}
		for _, p := range old.Solos {
			rt.solos = append(rt.solos, span{p.StartTick, p.EndTick})
		}
		if drums {
			for _, p := range old.Fills {
				rt.fills = append(rt.fills, span{p.StartTick, p.EndTick})
			}
		}
	}
	if old != nil {
		for _, p := range old.Rolls {
			rt.rolls = append(rt.rolls, span{p.StartTick, p.EndTick})
		}
	}
}

// ProjSection is one practice section as stored in a project file.
type ProjSection struct {
	Tick int64  `json:"tick"`
	Name string `json:"name"`
}

// ValidSections sorts sections by tick and drops empty names and repeated ticks
// (the later one wins).
func ValidSections(list []ProjSection) []ProjSection {
	byTick := map[int64]ProjSection{}
	for _, s := range list {
		if s.Name == "" || s.Tick < 0 {
			continue
		}
		byTick[s.Tick] = s
	}
	out := make([]ProjSection, 0, len(byTick))
	for _, s := range byTick {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Tick < out[j].Tick })
	return out
}

// SaveProjectSections writes the practice sections into dir's project file,
// keeping the other parts of it. Once written, they replace the chart's own.
func SaveProjectSections(dir string, list []ProjSection) error {
	doc, err := readProjectDoc(dir)
	if err != nil {
		return err
	}
	b, err := json.Marshal(ValidSections(list))
	if err != nil {
		return err
	}
	doc["sections"] = b
	return writeProjectDoc(dir, doc)
}

// applyProjectSections swaps in the project's sections, when it has any. It
// runs after the sync points are applied, so times come from the final tempo.
func applyProjectSections(c *Chart, dir string) error {
	doc, err := readProjectDoc(dir)
	if err != nil {
		return err
	}
	raw, ok := doc["sections"]
	if !ok {
		return nil
	}
	var list []ProjSection
	if err := json.Unmarshal(raw, &list); err != nil {
		return fmt.Errorf("%s: sections: %w", ProjectFile, err)
	}
	c.Sections = c.Sections[:0:0]
	for _, s := range ValidSections(list) {
		c.Sections = append(c.Sections, Section{Tick: s.Tick, Time: c.Tempo.Seconds(s.Tick), Name: s.Name})
	}
	return nil
}
