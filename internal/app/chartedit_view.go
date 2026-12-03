package app

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/mxygem/jam/internal/action"
	"github.com/mxygem/jam/internal/chart"
	"github.com/mxygem/jam/internal/engine"
	"github.com/mxygem/jam/internal/render"
)

// Where the editor puts the highway. It sits to the right of the sidebar, a
// little higher than in play so the lane letters fit under the strike line.
const (
	ceHighwayX     = 1180.0
	ceStrikeY      = 880.0
	ceTopY         = 140.0
	ceMaxNearWidth = 700.0
)

// editEngine is the engine the highway draws against while charting: nothing is
// ever hit or missed, so every gem looks as it does before it is played.
type editEngine struct {
	t  *chart.Track
	st engine.Stats
}

func (g *editEngine) Process(action.Event)         {}
func (g *editEngine) Advance(float64)              {}
func (g *editEngine) Stats() *engine.Stats         { return &g.st }
func (g *editEngine) Judgments() []engine.Judgment { return nil }
func (g *editEngine) Status(int) engine.NoteStatus { return engine.Pending }
func (g *editEngine) LaneHit(int) uint8            { return 0 }
func (g *editEngine) Multiplier() int              { return 1 }
func (g *editEngine) Done() bool                   { return false }
func (g *editEngine) Track() *chart.Track          { return g.t }
func (g *editEngine) Revive()                      {}

// SPAlive lights the notes of star power phrases, as the game does.
func (g *editEngine) SPAlive(i int) bool {
	return i >= 0 && i < len(g.t.Notes) && g.t.Notes[i].StarPower
}

// editView is the game's highway, set up to show the part being charted.
type editView struct {
	hw    render.Highway
	frame render.FrameState
	track *chart.Track // the part as the game would build it from the edited notes
	chart *chart.Chart // the chart with the editor's tempo map, for the beat lines
	eng   *editEngine
	sig   uint64 // what track was built from
}

// previewSig summarises everything the built track depends on, so it is
// rebuilt only when a note, the kit or the tempo map changes.
func (e *ChartEditor) previewSig() uint64 {
	h := uint64(14695981039346656037)
	mix := func(v int64) {
		h ^= uint64(v)
		h *= 1099511628211
	}
	mix(int64(e.tmRev))
	mix(int64(e.key.Inst))
	mix(int64(e.key.Diff))
	mix(int64(e.ed.mode))
	for _, list := range [][]chart.ProjSpan{e.ed.phr.StarPower, e.ed.phr.Solos, e.ed.phr.Fills} {
		for _, p := range list {
			mix(p.Start)
			mix(p.End)
		}
		mix(-2)
	}
	for i := range e.ed.notes {
		n := &e.ed.notes[i]
		mix(n.Tick)
		mix(n.Length)
		for _, l := range n.Lanes {
			mix(int64(l) + 1)
		}
		mix(-1)
		for _, l := range n.Cymbals {
			mix(int64(l) + 100)
		}
		for _, l := range n.Accents {
			mix(int64(l) + 200)
		}
		for _, l := range n.Ghosts {
			mix(int64(l) + 300)
		}
		if n.TwoX {
			mix(7)
		}
		for _, r := range n.Kind {
			mix(int64(r))
		}
	}
	return h
}

// syncView rebuilds the track the highway draws when the edited notes changed.
func (e *ChartEditor) syncView() {
	v := &e.view
	sig := e.previewSig()
	if v.track != nil && sig == v.sig {
		return
	}
	v.sig = sig
	ph := copyPhrases(e.ed.phr)
	v.track = e.c.PreviewTrack(e.key, e.ed.mode, e.ed.notes, &ph, e.tm, e.song.Ini)
	cc := *e.c
	cc.Tempo = e.tm
	v.chart = &cc
	v.eng = &editEngine{t: v.track}
}

// highwayCfg is the player's own highway shape (note speed, angle, width), moved
// to where the editor wants it.
func (e *ChartEditor) highwayCfg(a *App) render.HighwayConfig {
	hc := a.Settings.Highway
	if hc.NearWidth == 0 {
		hc = render.DefaultHighway()
	}
	hc.CenterX, hc.StrikeY, hc.TopY = ceHighwayX, ceStrikeY, ceTopY
	if hc.NearWidth > ceMaxNearWidth {
		hc.NearWidth = ceMaxNearWidth
	}
	return hc
}

// viewSeconds is the song time at the strike line: where the song is while it
// plays, the cursor when stopped.
func (e *ChartEditor) viewSeconds() float64 {
	if e.playing() {
		return e.songPos()
	}
	return e.tm.Seconds(e.ed.cursor)
}

// highwayLanes is how many lanes the highway draws for the part: the frets, or
// the pads (the kick is a bar across the strike line).
func (e *ChartEditor) highwayLanes() int {
	if !e.ed.drums {
		return 5
	}
	if e.ed.mode == chart.DrumsFiveLane {
		return 5
	}
	return 4
}

// drawHighway draws the notes of the part the way the game does, with the
// editor's cursor, snap grid and sync points over it.
func (e *ChartEditor) drawHighway(dst *ebiten.Image, a *App) {
	e.syncView()
	v := &e.view
	v.hw.Cfg = e.highwayCfg(a)
	now := e.viewSeconds()
	v.frame = render.FrameState{Now: now, Chart: v.chart, Track: v.track, Eng: v.eng, Fx: render.FxOff, ExpertPlus: true}
	for i := range v.frame.Flash {
		v.frame.Flash[i] = -100
		v.frame.PadHit[i] = -100
	}
	v.frame.MissFlash = -100
	if !e.ed.drums {
		for l, down := range e.frets.held {
			if down {
				v.frame.Held |= 1 << l
			}
		}
	}
	v.hw.Draw(dst, &v.frame)
	e.drawWave(dst, &v.hw, now)
	e.drawEditOverlay(dst, &v.hw, now)
	e.drawPhraseOverlay(dst, &v.hw, now)
	e.drawMouseHover(dst, &v.hw, now)
}

// drawEditOverlay draws what only the editor has: the snap grid between the
// beat lines, the sync points, the cursor row and the lane letters.
func (e *ChartEditor) drawEditOverlay(dst *ebiten.Image, h *render.Highway, now float64) {
	lanes := e.highwayLanes()
	look := h.Cfg.Lookahead
	left := func(z float64) float64 { return h.X(0, lanes, z) }
	right := func(z float64) float64 { return h.X(float64(lanes), lanes, z) }
	var b render.Batch

	// Grid steps finer than a beat (the beat lines are the highway's own).
	step, res := e.ed.step(), int64(e.ed.res)
	if step < res {
		t0 := int64(math.Floor(e.tm.Ticks(now - 0.14*look)))
		t1 := int64(math.Ceil(e.tm.Ticks(now + look)))
		if t0 < 0 {
			t0 = 0
		}
		count := 0
		for t := (t0 + step - 1) / step * step; t <= t1 && count < 600; t += step {
			count++
			if t%res == 0 {
				continue
			}
			z := h.Z(e.tm.Seconds(t) - now)
			if z < -0.14 || z > 1 {
				continue
			}
			c := render.WithAlpha(th.Text, 0.12*(1-math.Max(0, z)))
			y := h.Y(z)
			b.Line(dst, left(z), y, right(z), y, 1.2*h.Scale(z), c, c)
		}
	}

	// Sync points.
	for _, an := range e.anchors {
		z := h.Z(e.tm.Seconds(an.Tick) - now)
		if z < 0 || z > 1 {
			continue
		}
		c := render.WithAlpha(th.StarPower, 0.9*(1-z))
		b.Line(dst, left(z), h.Y(z), right(z), h.Y(z), 4*h.Scale(z), c, c)
	}

	// The cursor row: a wide soft band with a bright edge, over the gems.
	cz := h.Z(e.tm.Seconds(e.ed.cursor) - now)
	if cz >= -0.14 && cz <= 1 {
		s, y := h.Scale(cz), h.Y(cz)
		soft := render.WithAlpha(th.StarPower, 0.20)
		edge := render.WithAlpha(th.StarPower, 0.9)
		b.Line(dst, left(cz)-8*s, y, right(cz)+8*s, y, 30*s, soft, soft)
		b.Line(dst, left(cz)-8*s, y, right(cz)+8*s, y, 3*s, edge, edge)
	}
	b.Flush(dst)

	for _, an := range e.anchors {
		z := h.Z(e.tm.Seconds(an.Tick) - now)
		if z < 0 || z > 1 {
			continue
		}
		render.Text(dst, "sync", render.Cond, 22, right(z)+18, h.Y(z)-12, th.StarPower, render.Left)
	}

	// Lane letters under the strike line.
	ly := h.Y(0) + 46
	if e.ed.drums {
		render.Text(dst, e.laneName(chart.DrumKick), render.CondBold, 26, left(0)-30, h.Y(0)+6, e.laneColor(chart.DrumKick), render.Center)
		for l := 1; l <= lanes; l++ {
			render.Text(dst, e.laneName(l), render.CondBold, 26, h.X(float64(l-1)+0.5, lanes, 0), ly, e.laneColor(l), render.Center)
		}
		return
	}
	for l := 0; l < lanes; l++ {
		render.Text(dst, e.laneName(l), render.CondBold, 26, h.X(float64(l)+0.5, lanes, 0), ly, e.laneColor(l), render.Center)
	}
}
