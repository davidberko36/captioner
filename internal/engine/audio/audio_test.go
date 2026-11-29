package audio

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func requireFFmpeg(t *testing.T) { t.Helper(); requireFFmpegTB(t) }

func requireFFmpegTB(tb testing.TB) {
	tb.Helper()
	for _, bin := range []string{FFmpegPath, FFprobePath} {
		if _, err := exec.LookPath(bin); err != nil {
			tb.Skipf("%s not on PATH", bin)
		}
	}
}

// makeVideo generates a 2s test clip with ffmpeg's built-in sources.
func makeVideo(t *testing.T, withAudio bool) string {
	t.Helper()
	return makeClip(t, withAudio, 2)
}

// makeClip generates a test clip of the given length (44.1 kHz stereo audio).
func makeClip(tb testing.TB, withAudio bool, seconds int) string {
	tb.Helper()
	path := filepath.Join(tb.TempDir(), "clip.test.mp4")
	args := []string{"-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", fmt.Sprintf("color=c=black:s=64x64:r=5:d=%d", seconds)}
	if withAudio {
		args = append(args, "-f", "lavfi", "-i",
			fmt.Sprintf("sine=frequency=440:sample_rate=44100:duration=%d", seconds), "-ac", "2")
	}
	args = append(args, "-shortest", path)
	if out, err := exec.Command(FFmpegPath, args...).CombinedOutput(); err != nil {
		tb.Fatalf("making test video: %v: %s", err, out)
	}
	return path
}

func TestExtractResamplesToWhisperFormat(t *testing.T) {
	requireFFmpeg(t)
	ctx := context.Background()
	video := makeVideo(t, true)

	in, err := Probe(ctx, video)
	if err != nil {
		t.Fatal(err)
	}
	if in.SampleRate != 44100 || in.Channels != 2 {
		t.Fatalf("test fixture unexpected: %+v", in)
	}
	if in.Duration < time.Second {
		t.Errorf("duration = %v, want ~2s", in.Duration)
	}

	wav, cleanup, err := ExtractTemp(ctx, video)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Probe(ctx, wav)
	if err != nil {
		t.Fatal(err)
	}
	if out.SampleRate != WhisperSampleRate || out.Channels != 1 || out.Codec != "pcm_s16le" {
		t.Errorf("extracted audio = %+v, want 16000Hz mono pcm_s16le", out)
	}

	cleanup()
	if _, err := os.Stat(wav); !os.IsNotExist(err) {
		t.Errorf("cleanup didn't remove %s", wav)
	}
}

func TestProbeNoAudio(t *testing.T) {
	requireFFmpeg(t)
	_, err := Probe(context.Background(), makeVideo(t, false))
	if !errors.Is(err, ErrNoAudio) {
		t.Fatalf("err = %v, want ErrNoAudio", err)
	}
}

func TestExtractBadInput(t *testing.T) {
	requireFFmpeg(t)
	err := Extract(context.Background(), filepath.Join(t.TempDir(), "missing.mp4"), filepath.Join(t.TempDir(), "x.wav"))
	if err == nil {
		t.Fatal("expected error for missing input")
	}
}

func TestWavPathFor(t *testing.T) {
	cases := map[string]string{
		"video.mp4":               "video.wav",
		"my.holiday.clip.mkv":     "my.holiday.clip.wav",
		filepath.Join("a.b", "c"): filepath.Join("a.b", "c") + ".wav",
	}
	for in, want := range cases {
		if got := WavPathFor(in); got != want {
			t.Errorf("WavPathFor(%q) = %q, want %q", in, got, want)
		}
	}
}
