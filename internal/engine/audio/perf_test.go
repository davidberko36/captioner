package audio

// Efficiency checks. Two kinds:
//   - Test* guards: hard pass/fail budgets, generous enough to never flake on a
//     CI runner, but they catch real regressions (e.g. accidentally decoding
//     video, or running ffmpeg twice). Skipped with -short.
//   - Benchmark*: precise numbers. CI runs them on the PR and on the base branch
//     and posts a benchstat comparison to the job summary.

import (
	"context"
	"testing"
	"time"
)

// sampleProbe is real ffprobe output for a typical mp4 with AAC audio.
var sampleProbe = []byte(`{
    "programs": [],
    "stream_groups": [],
    "streams": [{"codec_name": "aac", "sample_rate": "44100", "channels": 2}],
    "format": {"duration": "3725.480000"}
}`)

// Extraction must run far faster than real time. ffmpeg does pure audio
// extraction at hundreds of x real time; 20x is a loose floor that still fails
// if, say, the video stream starts being decoded.
func TestExtractSpeed(t *testing.T) {
	if testing.Short() {
		t.Skip("perf guard skipped in -short mode")
	}
	requireFFmpeg(t)
	const clipSeconds = 60
	const minSpeedup = 20.0

	video := makeClip(t, true, clipSeconds)
	out := t.TempDir() + "/out.wav"
	if err := Extract(context.Background(), video, out); err != nil { // warm up disk cache
		t.Fatal(err)
	}

	start := time.Now()
	if err := Extract(context.Background(), video, out); err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)

	speedup := float64(clipSeconds*time.Second) / float64(elapsed)
	t.Logf("extracted %ds of audio in %v (%.0fx real time)", clipSeconds, elapsed, speedup)
	if speedup < minSpeedup {
		t.Errorf("extraction ran at %.1fx real time, want >= %.0fx", speedup, minSpeedup)
	}
}

// Parsing probe output is on every job's hot path; keep it allocation-light.
func TestParseProbeAllocs(t *testing.T) {
	const maxAllocs = 60 // ~35 today (Go 1.24); headroom for stdlib changes
	allocs := testing.AllocsPerRun(100, func() {
		if _, err := parseProbe(sampleProbe); err != nil {
			t.Fatal(err)
		}
	})
	if allocs > maxAllocs {
		t.Errorf("parseProbe allocates %.0f times per call, budget is %d", allocs, maxAllocs)
	}
}

func BenchmarkParseProbe(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := parseProbe(sampleProbe); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkExtract30s(b *testing.B) {
	requireFFmpegTB(b)
	video := makeClip(b, true, 30)
	out := b.TempDir() + "/out.wav"
	ctx := context.Background()
	for b.Loop() {
		if err := Extract(ctx, video, out); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkProbe(b *testing.B) {
	requireFFmpegTB(b)
	video := makeClip(b, true, 2)
	ctx := context.Background()
	for b.Loop() {
		if _, err := Probe(ctx, video); err != nil {
			b.Fatal(err)
		}
	}
}
