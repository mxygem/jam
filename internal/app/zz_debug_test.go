package app

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/mxygem/jam/internal/chart"
	"github.com/mxygem/jam/internal/playback"
)

func TestZZWaveDebug(t *testing.T) {
	dir := editorSong(t)
	h, e, _ := startEditor(t, dir, chart.Guitar)
	w := &playback.Waveform{PerSec: 100, Peaks: make([]float32, 3000)}
	for i := range w.Peaks {
		w.Peaks[i] = 0.8
	}
	e.wave.Store(w)
	h.idle(0.1)
	e.view.hw.Cfg = e.highwayCfg(h.a)
	now := e.viewSeconds()
	t.Logf("now=%v look=%v peak=%v off=%v lanes=%d", now, e.view.hw.Cfg.Lookahead, w.Peak(now, now+1), e.waveOff, e.highwayLanes())
	read := func() []byte {
		p := make([]byte, 1920*1080*4)
		h.screen.ReadPixels(p)
		return p
	}
	before := read()
	e.drawWave(h.screen, &e.view.hw, now)
	after := read()
	h.shot("zz-wave")
	n := 0
	for i := range before {
		if before[i] != after[i] {
			n++
		}
	}
	t.Logf("changed bytes: %d", n)
}

var _ = ebiten.KeyA
