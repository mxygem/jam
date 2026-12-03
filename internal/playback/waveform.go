package playback

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

// WaveformRate is how many peaks the editor's waveform keeps per second.
const WaveformRate = 100

// Waveform is how loud a song is over time: the peak of each 1/PerSec second,
// scaled so the loud parts reach 1.
type Waveform struct {
	PerSec int
	Peaks  []float32
}

// Seconds is how long the waveform runs.
func (w *Waveform) Seconds() float64 {
	if w == nil || w.PerSec == 0 {
		return 0
	}
	return float64(len(w.Peaks)) / float64(w.PerSec)
}

// Peak is the loudest peak between t0 and t1 seconds (0 outside the song).
func (w *Waveform) Peak(t0, t1 float64) float32 {
	if w == nil || w.PerSec == 0 || len(w.Peaks) == 0 {
		return 0
	}
	if t1 < t0 {
		t0, t1 = t1, t0
	}
	i0 := int(math.Floor(t0 * float64(w.PerSec)))
	i1 := int(math.Floor(t1 * float64(w.PerSec)))
	if i1 < 0 || i0 >= len(w.Peaks) {
		return 0
	}
	i0 = max(i0, 0)
	i1 = min(i1, len(w.Peaks)-1)
	// A wide span (the far end of the highway) is sampled, not walked.
	stride := 1 + (i1-i0)/64
	var m float32
	for i := i0; i <= i1; i += stride {
		if w.Peaks[i] > m {
			m = w.Peaks[i]
		}
	}
	return m
}

// binner turns 16-bit stereo audio, fed in any size of piece, into peaks.
type binner struct {
	frames int // frames per peak
	count  int
	cur    int
	peaks  []float32
	spare  []byte // an incomplete frame carried between writes
}

func newBinner(perSec int) *binner { return &binner{frames: max(1, SampleRate/perSec)} }

func (b *binner) write(p []byte) {
	if len(b.spare) > 0 {
		p = append(b.spare, p...)
		b.spare = nil
	}
	n := len(p) &^ 3
	for i := 0; i < n; i += 4 {
		l := int(int16(binary.LittleEndian.Uint16(p[i:])))
		r := int(int16(binary.LittleEndian.Uint16(p[i+2:])))
		if l < 0 {
			l = -l
		}
		if r < 0 {
			r = -r
		}
		b.cur = max(b.cur, l, r)
		b.count++
		if b.count == b.frames {
			b.peaks = append(b.peaks, float32(b.cur)/32768)
			b.count, b.cur = 0, 0
		}
	}
	if n < len(p) {
		b.spare = append([]byte(nil), p[n:]...)
	}
}

func (b *binner) finish() []float32 {
	if b.count > 0 {
		b.peaks = append(b.peaks, float32(b.cur)/32768)
		b.count, b.cur = 0, 0
	}
	return b.peaks
}

// peaksOfFile decodes one file and returns its peaks. ogg, mp3 and wav are
// read in pieces; anything else goes through ffmpeg.
func peaksOfFile(ctx context.Context, path, ffmpeg string, perSec int) ([]float32, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".ogg" || ext == ".mp3" || ext == ".wav" {
		if p, err := nativePeaks(ctx, path, ext, perSec); err == nil {
			return p, nil
		} else if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	if ffmpeg == "" {
		return nil, ErrNeedFFmpeg
	}
	pcm, err := decodeFFmpeg(ffmpeg, path)
	if err != nil {
		return nil, err
	}
	b := newBinner(perSec)
	b.write(pcm)
	return b.finish(), nil
}

func nativePeaks(ctx context.Context, path, ext string, perSec int) ([]float32, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var s io.Reader
	switch ext {
	case ".ogg":
		s, err = vorbis.DecodeWithSampleRate(SampleRate, f)
	case ".mp3":
		s, err = mp3.DecodeWithSampleRate(SampleRate, f)
	default:
		s, err = wav.DecodeWithSampleRate(SampleRate, f)
	}
	if err != nil {
		return nil, err
	}
	b := newBinner(perSec)
	buf := make([]byte, 1<<16)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, err := s.Read(buf)
		b.write(buf[:n])
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	return b.finish(), nil
}

// WaveformStems picks the files the waveform is drawn from: every stem except
// the preview and the crowd.
func WaveformStems(stems map[string]string) []string {
	var paths []string
	for name, p := range stems {
		if name != "preview" && name != "crowd" {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)
	return paths
}

// BuildWaveform decodes the files and sums their peaks (stems are split from
// one master, so together they are the song). Files that fail to decode are
// skipped unless all of them do.
func BuildWaveform(ctx context.Context, paths []string, ffmpeg string) (*Waveform, error) {
	if len(paths) == 0 {
		return nil, errors.New("song has no audio files")
	}
	type result struct {
		peaks []float32
		err   error
	}
	results := make([]result, len(paths))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 3) // a few files at a time keeps memory modest
	for i, p := range paths {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			peaks, err := peaksOfFile(ctx, p, ffmpeg, WaveformRate)
			results[i] = result{peaks, err}
		}()
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var sum []float32
	var errs []error
	for i, r := range results {
		if r.err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", filepath.Base(paths[i]), r.err))
			continue
		}
		if len(r.peaks) > len(sum) {
			sum = append(sum, make([]float32, len(r.peaks)-len(sum))...)
		}
		for j, v := range r.peaks {
			sum[j] += v
		}
	}
	if sum == nil {
		return nil, errors.Join(errs...)
	}
	return &Waveform{PerSec: WaveformRate, Peaks: normalize(sum)}, nil
}

// normalize scales peaks so the 99.5th percentile is 1 (a few loud clicks
// shouldn't flatten the rest), clipping what is above it.
func normalize(p []float32) []float32 {
	sorted := append([]float32(nil), p...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	top := sorted[min(len(sorted)-1, len(sorted)*995/1000)]
	if top <= 0 {
		return p
	}
	for i, v := range p {
		p[i] = min(1, v/top)
	}
	return p
}
