package app

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/mxygem/jam/internal/chart"
	"github.com/mxygem/jam/internal/render"
)

// The mouse works on the game highway in notes mode: a click on a lane puts a
// note on the row under the pointer, dragging up from a new note gives it a
// sustain, a click on a note removes it, the wheel moves the cursor. The
// cursor itself stays where it is, so the view doesn't jump while you click.

// Depths the pointer can reach: a little below the strike line up to the top.
const (
	ceZMin = -0.12
	ceZMax = 1.0
	// The kick of a drum part is the bar left of the highway, where its
	// letter is.
	ceKickReach = 110.0
)

// mouseCell is the row and lane under the pointer.
type mouseCell struct {
	tick int64
	lane int // the part's own lane number (the kick is chart.DrumKick)
}

// mouseDrag is a press that is still held.
type mouseDrag struct {
	on    bool
	fresh bool // the press made the note (otherwise releasing without a drag removes it)
	moved bool // the sustain was changed by dragging
	tick  int64
	lane  int
}

// zAtY is the highway depth at screen y, when y is on the highway.
func zAtY(h *render.Highway, y float64) (float64, bool) {
	if y > h.Y(ceZMin) || y < h.Y(ceZMax) {
		return 0, false
	}
	lo, hi := ceZMin, ceZMax
	for i := 0; i < 32; i++ {
		mid := (lo + hi) / 2
		if h.Y(mid) > y {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, true
}

// pointer finds the grid row and lane at a screen position. tickOK is false off
// the highway's rows; laneOK is false when x is off the lanes (and the kick bar).
func (e *ChartEditor) pointer(a *App, mx, my float64) (c mouseCell, tickOK, laneOK bool) {
	h := &e.view.hw
	h.Cfg = e.highwayCfg(a)
	z, ok := zAtY(h, my)
	if !ok {
		return c, false, false
	}
	t := e.viewSeconds() + z*h.Cfg.Lookahead
	c.tick = e.ed.snap(e.tm.Ticks(t))
	lanes := e.highwayLanes()
	x0, x1 := h.X(0, lanes, z), h.X(float64(lanes), lanes, z)
	switch {
	case mx >= x0 && mx < x1:
		p := int((mx - x0) / (x1 - x0) * float64(lanes))
		c.lane = min(p, lanes-1)
		if e.ed.drums {
			c.lane++
		}
		return c, true, true
	case e.ed.drums && mx < x0 && mx >= x0-ceKickReach:
		c.lane = chart.DrumKick
		return c, true, true
	}
	return c, true, false
}

// at runs fn with the cursor on tick, then puts the cursor back.
func (e *ChartEditor) at(tick int64, fn func()) {
	was := e.ed.cursor
	e.ed.cursor = tick
	fn()
	e.ed.cursor = was
}

// mouseNotes reads the mouse in notes mode.
func (e *ChartEditor) mouseNotes(a *App, now float64) {
	m := a.Mouse
	e.hoverOK = false
	if e.playing() || e.prompt != nil || e.mode != modeNotes {
		e.drag = mouseDrag{}
		return
	}
	if m.Wheel != 0 {
		n := int(math.Copysign(math.Ceil(math.Abs(m.Wheel)), m.Wheel))
		if e.shift() {
			n *= e.ed.res / int(e.ed.step())
		}
		e.ed.moveSteps(n)
	}
	c, tickOK, laneOK := e.pointer(a, m.X, m.Y)
	if tickOK && laneOK {
		e.hover, e.hoverOK = c, true
	}
	if m.Click && tickOK && laneOK {
		e.mousePress(c, now)
	}
	if m.Right && tickOK && laneOK {
		e.mouseRemove(c)
	}
	if e.drag.on {
		if !m.Down {
			e.mouseRelease()
		} else if tickOK {
			e.mouseSustain(c.tick)
		}
	}
}

func (e *ChartEditor) mousePress(c mouseCell, now float64) {
	if e.ed.drums && e.ctrl() {
		e.at(c.tick, func() {
			if !e.ed.CycleMark(c.lane) {
				e.setStatus(now, "Click a note with this drum to mark it.")
			}
		})
		return
	}
	if e.ed.drums && e.shift() {
		e.at(c.tick, func() {
			if !e.ed.ToggleCymbal(c.lane) {
				e.setStatus(now, "Cymbals: a pro kit marks yellow, blue or green on a note.")
			}
		})
		return
	}
	i := e.ed.index(c.tick)
	has := i >= 0 && hasLane(e.ed.notes[i].Lanes, c.lane)
	e.drag = mouseDrag{on: true, fresh: !has, tick: c.tick, lane: c.lane}
	if !has {
		e.at(c.tick, func() { e.ed.ToggleLane(c.lane) })
	}
}

// mouseSustain stretches the pressed note up to the row under the pointer.
// Dragging back to the note removes the sustain.
func (e *ChartEditor) mouseSustain(tick int64) {
	d := &e.drag
	if e.ed.drums {
		return
	}
	length := tick - d.tick
	if length < e.ed.step() {
		if !d.moved {
			return
		}
		length = 0
	}
	i := e.ed.index(d.tick)
	if i < 0 || e.ed.notes[i].Length == length {
		return
	}
	set := func() {
		e.ed.notes[i].Length = length
		e.ed.dirty = true
	}
	if d.fresh || d.moved {
		set() // the press's own undo step already covers it
	} else {
		e.ed.edit("sustain", set)
	}
	d.moved = true
}

// mouseRelease ends a press. A held click on a note that was not dragged
// takes that lane off the note.
func (e *ChartEditor) mouseRelease() {
	d := e.drag
	e.drag = mouseDrag{}
	if d.on && !d.fresh && !d.moved {
		e.at(d.tick, func() { e.ed.ToggleLane(d.lane) })
	}
}

// mouseRemove (right click) takes the lane off the note under the pointer.
func (e *ChartEditor) mouseRemove(c mouseCell) {
	if i := e.ed.index(c.tick); i >= 0 && hasLane(e.ed.notes[i].Lanes, c.lane) {
		e.at(c.tick, func() { e.ed.ToggleLane(c.lane) })
	}
}

// drawMouseHover shows where a click would put a note.
func (e *ChartEditor) drawMouseHover(dst *ebiten.Image, h *render.Highway, now float64) {
	if !e.hoverOK || e.playing() {
		return
	}
	lanes := e.highwayLanes()
	z := h.Z(e.tm.Seconds(e.hover.tick) - now)
	if z < ceZMin || z > ceZMax {
		return
	}
	s, y := h.Scale(z), h.Y(z)
	x0, x1 := h.X(0, lanes, z), h.X(float64(lanes), lanes, z)
	c := render.WithAlpha(th.Text, 0.8)
	var b render.Batch
	if e.ed.drums && e.hover.lane == chart.DrumKick {
		b.Line(dst, x0-ceKickReach*s, y, x1, y, 8*s, render.WithAlpha(th.Text, 0.18), c)
	} else {
		pos := float64(e.hover.lane)
		if e.ed.drums {
			pos--
		}
		rx := (x1 - x0) / float64(lanes) * 0.38
		b.Ellipse(dst, h.X(pos+0.5, lanes, z), y, rx, rx*0.45, c, render.WithAlpha(th.Text, 0.25))
	}
	b.Flush(dst)
}
