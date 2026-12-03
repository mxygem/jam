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
	img := ebiten.NewImage(1920, 1080)
	e.view.hw.Cfg = e.highwayCfg(h.a)
	now := e.viewSeconds()
	t.Logf("now=%v look=%v peak=%v off=%v lanes=%d", now, e.view.hw.Cfg.Lookahead, w.Peak(now, now+1), e.waveOff, e.highwayLanes())
	e.drawWave(img, &e.view.hw, now)
	pix := make([]byte, 1920*1080*4)
	img.ReadPixels(pix)
	n := 0
	for i := 3; i < len(pix); i += 4 {
		if pix[i] != 0 {
			n++
		}
	}
	t.Logf("lit pixels: %d", n)
}
