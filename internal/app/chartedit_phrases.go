package app

import (
	"image/color"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/mxygem/jam/internal/chart"
	"github.com/mxygem/jam/internal/render"
)

// phraseKind is a kind of phrase a part can have.
type phraseKind uint8

const (
	phraseStarPower phraseKind = iota
	phraseSolo
	phraseFill
)

func (k phraseKind) title() string {
	switch k {
	case phraseSolo:
		return "Solo"
	case phraseFill:
		return "Drum fill"
	}
	return "Star power"
}

// key is the key that marks this kind of phrase, for messages.
func (k phraseKind) key() string {
	switch k {
	case phraseSolo:
		return "O"
	case phraseFill:
		return "F"
	}
	return "P"
}

// phrasePending is a phrase whose start is marked and whose end is not yet.
type phrasePending struct {
	on   bool
	kind phraseKind
	tick int64
}

// spans is the list of phrases of a kind.
func (e *chartEdit) spans(k phraseKind) *[]chart.ProjSpan {
	switch k {
	case phraseSolo:
		return &e.phr.Solos
	case phraseFill:
		return &e.phr.Fills
	}
	return &e.phr.StarPower
}

// covers reports whether a phrase of kind k takes in tick. Star power stops
// short of its end; solos and fills include it.
func covers(k phraseKind, s chart.ProjSpan, tick int64) bool {
	if k == phraseStarPower {
		if s.End <= s.Start {
			return tick == s.Start
		}
		return tick >= s.Start && tick < s.End
	}
	return tick >= s.Start && tick <= max(s.Start, s.End)
}

// phraseAt is the index of the phrase of kind k that takes in tick, or -1.
func (e *chartEdit) phraseAt(k phraseKind, tick int64) int {
	for i, s := range *e.spans(k) {
		if covers(k, s, tick) {
			return i
		}
	}
	return -1
}

// lastTick is the last tick a phrase takes in.
func lastTick(k phraseKind, s chart.ProjSpan) int64 {
	if k == phraseStarPower {
		return max(s.Start, s.End-1)
	}
	return max(s.Start, s.End)
}

// addPhrase adds a phrase from start through the note at last. It returns false
// when it would overlap a phrase of the same kind.
func (e *chartEdit) addPhrase(k phraseKind, start, last int64) bool {
	end := last
	if k == phraseStarPower {
		end = last + 1
	}
	for _, s := range *e.spans(k) {
		if start <= lastTick(k, s) && s.Start <= last {
			return false
		}
	}
	list := append(*e.spans(k), chart.ProjSpan{Start: start, End: end})
	sort.Slice(list, func(i, j int) bool { return list[i].Start < list[j].Start })
	*e.spans(k) = list
	e.dirty = true
	return true
}

// removePhrase removes the i'th phrase of a kind.
func (e *chartEdit) removePhrase(k phraseKind, i int) {
	list := *e.spans(k)
	*e.spans(k) = append(append([]chart.ProjSpan(nil), list[:i]...), list[i+1:]...)
	e.dirty = true
}

// PhraseKey is the key for a kind of phrase. With the cursor inside a phrase of
// that kind it removes the phrase. Otherwise the first press marks the start
// and the second, on the last note, completes it. It returns what to tell the
// player.
func (e *chartEdit) PhraseKey(k phraseKind) string {
	if i := e.phraseAt(k, e.cursor); i >= 0 {
		e.edit("phrase", func() { e.removePhrase(k, i) })
		e.pend = phrasePending{}
		return k.title() + " phrase removed."
	}
	if e.pend.on && e.pend.kind == k {
		start := e.pend.tick
		e.pend = phrasePending{}
		if e.cursor < start {
			return "The end comes before the start. Press " + k.key() + " at the first note to start again."
		}
		ok := false
		e.edit("phrase", func() { ok = e.addPhrase(k, start, e.cursor) })
		if !ok {
			return k.title() + " phrases can't overlap."
		}
		return k.title() + " phrase added."
	}
	e.pend = phrasePending{on: true, kind: k, tick: e.cursor}
	return k.title() + " starts here. Move to the last note and press " + k.key() + " again (Esc cancels)."
}

// phrasesAt names the phrases that take in tick, for the sidebar.
func (e *chartEdit) phrasesAt(tick int64) string {
	out := ""
	for _, k := range []phraseKind{phraseStarPower, phraseSolo, phraseFill} {
		if e.phraseAt(k, tick) >= 0 {
			if out != "" {
				out += ", "
			}
			out += k.title()
		}
	}
	if out == "" {
		return "none"
	}
	return out
}

func copySpans(src []chart.ProjSpan) []chart.ProjSpan {
	if src == nil {
		return nil
	}
	return append(make([]chart.ProjSpan, 0, len(src)), src...)
}

func copyPhrases(p chart.ProjPhrases) chart.ProjPhrases {
	return chart.ProjPhrases{StarPower: copySpans(p.StarPower), Solos: copySpans(p.Solos), Fills: copySpans(p.Fills)}
}

// --- sections ---

// namePrompt is the section name being typed.
type namePrompt struct {
	tick   int64
	text   []rune
	rename bool
}

// sectionNear finds the section within half a beat of tick, or -1.
func (e *ChartEditor) sectionNear(tick int64) int {
	half := int64(e.ed.res) / 2
	for i, s := range e.secs {
		if d := s.Tick - tick; d <= half && d >= -half {
			return i
		}
	}
	return -1
}

// sectionAt is the name of the section that the tick falls in, or "".
func (e *ChartEditor) sectionAt(tick int64) string {
	name := ""
	for _, s := range e.secs {
		if s.Tick > tick {
			break
		}
		name = s.Name
	}
	return name
}

// setSections replaces the sections and marks them unsaved.
func (e *ChartEditor) setSections(list []chart.ProjSection) {
	e.secs = chart.ValidSections(list)
	e.secDirty = true
}

// sectionKey is N (name a section here, or rename the one here) and Shift+N
// (remove the section here).
func (e *ChartEditor) sectionKey(now float64) {
	tick := e.ed.cursor
	i := e.sectionNear(tick)
	if e.shift() {
		if i < 0 {
			e.setStatus(now, "No section near the cursor.")
			return
		}
		name := e.secs[i].Name
		e.setSections(append(append([]chart.ProjSection(nil), e.secs[:i]...), e.secs[i+1:]...))
		e.setStatus(now, "Section \""+name+"\" removed.")
		return
	}
	p := &namePrompt{tick: tick}
	if i >= 0 {
		p.tick, p.text, p.rename = e.secs[i].Tick, []rune(e.secs[i].Name), true
	}
	e.prompt = p
}

// updatePrompt takes the keys while a section name is being typed.
func (e *ChartEditor) updatePrompt(now float64) {
	p := e.prompt
	switch {
	case e.keys.just(ebiten.KeyEscape):
		e.prompt = nil
		return
	case e.keys.just(ebiten.KeyEnter) || e.keys.just(ebiten.KeyNumpadEnter):
		name := string(p.text)
		e.prompt = nil
		if name == "" {
			e.setStatus(now, "A section needs a name.")
			return
		}
		next := make([]chart.ProjSection, 0, len(e.secs)+1)
		for _, s := range e.secs {
			if s.Tick != p.tick {
				next = append(next, s)
			}
		}
		e.setSections(append(next, chart.ProjSection{Tick: p.tick, Name: name}))
		verb := "added"
		if p.rename {
			verb = "renamed"
		}
		e.setStatus(now, "Section \""+name+"\" "+verb+".")
		return
	case e.keys.repeat(ebiten.KeyBackspace):
		if n := len(p.text); n > 0 {
			p.text = p.text[:n-1]
		}
	}
	for _, r := range e.keys.typed() {
		if r >= 32 && r != 127 && len(p.text) < 40 {
			p.text = append(p.text, r)
		}
	}
}

// --- drawing ---

// drawPhraseOverlay draws the phrases along the rails, the sections and the
// pending phrase start on the highway.
func (e *ChartEditor) drawPhraseOverlay(dst *ebiten.Image, h *render.Highway, now float64) {
	lanes := e.highwayLanes()
	var b render.Batch
	clip := func(a, c int64) (z0, z1 float64, ok bool) {
		z0 = h.Z(e.tm.Seconds(a) - now)
		z1 = h.Z(e.tm.Seconds(c) - now)
		if z1 < -0.14 || z0 > 1 {
			return 0, 0, false
		}
		return math.Max(z0, -0.14), math.Min(z1, 1), true
	}
	rail := func(k phraseKind, s chart.ProjSpan, side float64, off float64, c color.Color) {
		z0, z1, ok := clip(s.Start, lastTick(k, s)+1)
		if !ok {
			return
		}
		const segs = 12
		for i := 0; i < segs; i++ {
			za := z0 + (z1-z0)*float64(i)/segs
			zb := z0 + (z1-z0)*float64(i+1)/segs
			sa, sb := h.Scale(za), h.Scale(zb)
			xa := h.X(side, lanes, za) + off*sa
			xb := h.X(side, lanes, zb) + off*sb
			ca := render.WithAlpha(c, 0.85*(1-math.Max(0, za)))
			cb := render.WithAlpha(c, 0.85*(1-math.Max(0, zb)))
			b.Line(dst, xa, h.Y(za), xb, h.Y(zb), 10*(sa+sb)/2, ca, cb)
		}
	}
	for _, s := range e.ed.phr.StarPower {
		rail(phraseStarPower, s, 0, -22, th.StarPower)
	}
	for _, s := range e.ed.phr.Solos {
		rail(phraseSolo, s, float64(lanes), 22, th.Lanes[2])
	}
	for _, s := range e.ed.phr.Fills {
		rail(phraseFill, s, float64(lanes), 40, th.Lanes[3])
	}
	if p := e.ed.pend; p.on {
		z := h.Z(e.tm.Seconds(p.tick) - now)
		if z >= -0.14 && z <= 1 {
			c := render.WithAlpha(th.StarPower, 0.9)
			b.Line(dst, h.X(0, lanes, z)-30*h.Scale(z), h.Y(z), h.X(float64(lanes), lanes, z)+30*h.Scale(z), h.Y(z), 3*h.Scale(z), c, c)
		}
	}
	for _, s := range e.secs {
		z := h.Z(e.tm.Seconds(s.Tick) - now)
		if z < -0.14 || z > 1 {
			continue
		}
		c := render.WithAlpha(th.Accent, 0.9*(1-math.Max(0, z)))
		b.Line(dst, h.X(0, lanes, z)-8*h.Scale(z), h.Y(z), h.X(float64(lanes), lanes, z)+8*h.Scale(z), h.Y(z), 5*h.Scale(z), c, c)
	}
	b.Flush(dst)

	for _, s := range e.secs {
		z := h.Z(e.tm.Seconds(s.Tick) - now)
		if z < -0.14 || z > 1 {
			continue
		}
		render.Text(dst, s.Name, render.CondBold, 24, h.X(0, lanes, z)-34*h.Scale(z), h.Y(z)-14, th.Accent, render.Right)
	}
}

// drawPrompt shows the section name being typed.
func (e *ChartEditor) drawPrompt(dst *ebiten.Image, x, y float64) {
	p := e.prompt
	title := "Name this section"
	if p.rename {
		title = "Rename this section"
	}
	render.Text(dst, title, render.Cond, 26, x, y, th.TextDim, render.Left)
	render.RoundRect(dst, x, y+34, 520, 52, 10, render.WithAlpha(th.Accent, 0.25))
	render.Text(dst, string(p.text)+"_", render.UIBold, 30, x+16, y+42, th.Text, render.Left)
	render.Text(dst, "Enter keeps it   Esc cancels", render.Cond, 22, x, y+96, th.TextDim, render.Left)
}

// sectionLabel is the sidebar's line for the sections.
func (e *ChartEditor) sectionLabel() string {
	if name := e.sectionAt(e.ed.cursor); name != "" {
		return name
	}
	if len(e.secs) == 0 {
		return "none (N adds one)"
	}
	return "before the first"
}

// phraseHelp is the hint under the sidebar for the keys that mark phrases.
func (e *ChartEditor) phraseHelp() string {
	if e.ed.drums {
		return "P star power   O solo   F fill   N section (Shift+N removes)"
	}
	return "P star power   O solo   N section (Shift+N removes)"
}
