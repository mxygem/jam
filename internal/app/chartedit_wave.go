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
	var b render.Batch
	prevZ := ceZMin
	for i := 1; i <= rows; i++ {
		z := ceZMin + (ceZMax-ceZMin)*float64(i)/rows
		amp := float64(w.Peak(now+prevZ*look, now+z*look))
		if amp > 0 {
			amp = math.Pow(amp, 0.7)
			y0, y1 := h.Y(prevZ), h.Y(z)
			left, right := h.X(0, lanes, z), h.X(float64(lanes), lanes, z)
			cx, half := (left+right)/2, (right-left)/2*0.96*amp
			c := render.WithAlpha(th.Accent, 0.30*(1-0.7*math.Max(0, z)))
			b.Line(dst, cx-half, (y0+y1)/2, cx+half, (y0+y1)/2, math.Abs(y0-y1)+1, c, c)
		}
		prevZ = z
	}
	b.Flush(dst)
}
