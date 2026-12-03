package app

import (
	"context"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/mxygem/jam/internal/playback"
	"github.com/mxygem/jam/internal/render"
)

// startWave builds the song's waveform in the background. The editor draws it
// once it is ready.
func (e *ChartEditor) startWave(a *App) {
	if a.NoAudio || e.waveStarted {
		return
	}
	e.waveStarted = true
	ctx, cancel := context.WithCancel(context.Background())
	e.waveCancel = cancel
	paths := playback.WaveformStems(e.song.Stems)
	ffmpeg := a.FFmpeg
	go func() {
		if w, err := playback.BuildWaveform(ctx, paths, ffmpeg); err == nil {
			e.wave.Store(w)
		}
	}()
}

// drawWave draws the song's loudness down the highway, as a soft shape behind
// the notes that lines up with the beat lines. Rows are drawn from the strike
// line's depth to the top; each takes the peak of the time it covers.
func (e *ChartEditor) drawWave(dst *ebiten.Image, h *render.Highway, now float64) {
	w := e.wave.Load()
	if w == nil || e.waveOff {
		return
	}
	lanes := e.highwayLanes()
	look := h.Cfg.Lookahead
	const rows = 180
	// One outline point per row, joined into a single smooth shape.
	type pt struct{ y, l, r, z float64 }
	pts := make([]pt, 0, rows+1)
	for i := 0; i <= rows; i++ {
		z := ceZMin + (ceZMax-ceZMin)*float64(i)/rows
		z0, z1 := z-(ceZMax-ceZMin)/rows/2, z+(ceZMax-ceZMin)/rows/2
		amp := float64(w.Peak(now+z0*look, now+z1*look))
		left, right := h.X(0, lanes, z), h.X(float64(lanes), lanes, z)
		cx, half := (left+right)/2, (right-left)/2*0.96*math.Pow(amp, 0.7)
		pts = append(pts, pt{h.Y(z), cx - half, cx + half, z})
	}
	var b render.Batch
	for i := 1; i < len(pts); i++ {
		p, q := pts[i-1], pts[i]
		if q.r-q.l < 0.5 && p.r-p.l < 0.5 {
			continue
		}
		cp := render.WithAlpha(th.Text, 0.34*(1-0.6*math.Max(0, p.z)))
		cq := render.WithAlpha(th.Text, 0.34*(1-0.6*math.Max(0, q.z)))
		b.Quad(dst, p.l, p.y, p.r, p.y, q.r, q.y, q.l, q.y, cp, cp, cq, cq)
	}
	b.Flush(dst)
}
