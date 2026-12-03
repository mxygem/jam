package playback

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestWaveformFollowsLoudness(t *testing.T) {
	// One second of silence, then one second at half scale, then silence.
	pcm := NewPCM(3)
	for i := SampleRate; i < 2*SampleRate; i++ {
		pcm[i] = 0.5
	}
	path := filepath.Join(t.TempDir(), "song.wav")
	if err := os.WriteFile(path, pcm.WAV(), 0o644); err != nil {
		t.Fatal(err)
	}
	w, err := BuildWaveform(context.Background(), []string{path}, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := w.Seconds(); got < 2.9 || got > 3.1 {
		t.Errorf("length = %.2fs, want about 3", got)
	}
	if v := w.Peak(0.2, 0.6); v != 0 {
		t.Errorf("silence peak = %v", v)
	}
	if v := w.Peak(1.2, 1.6); v < 0.99 {
		t.Errorf("loud part peak = %v, want 1 after scaling", v)
	}
	if v := w.Peak(2.3, 2.8); v != 0 {
		t.Errorf("trailing silence peak = %v", v)
	}
	if v := w.Peak(10, 11); v != 0 {
		t.Errorf("past the end = %v", v)
	}
}

func TestWaveformSkipsBrokenFiles(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "a.wav")
	pcm := NewPCM(1)
	pcm[100] = 0.3
	_ = os.WriteFile(good, pcm.WAV(), 0o644)
	bad := filepath.Join(dir, "b.wav")
	_ = os.WriteFile(bad, []byte("not audio"), 0o644)
	if _, err := BuildWaveform(context.Background(), []string{bad, good}, ""); err != nil {
		t.Fatalf("a bad stem should be skipped: %v", err)
	}
	if _, err := BuildWaveform(context.Background(), []string{bad}, ""); err == nil {
		t.Errorf("all files bad should be an error")
	}
}
