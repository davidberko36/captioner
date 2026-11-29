// Package audio wraps ffmpeg/ffprobe to turn a video into audio whisper can read.
package audio

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Binary paths. Override these if ffmpeg/ffprobe aren't on PATH.
var (
	FFmpegPath  = "ffmpeg"
	FFprobePath = "ffprobe"
)

// WhisperSampleRate is the sample rate whisper models expect.
const WhisperSampleRate = 16000

// run executes a command and folds stderr into the returned error.
func run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%s: %w: %s", filepath.Base(name), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

// Extract pulls the first audio stream out of inputPath and writes it to
// outputPath as 16 kHz mono 16-bit PCM WAV, which is what whisper wants.
// An existing file at outputPath is overwritten.
func Extract(ctx context.Context, inputPath, outputPath string) error {
	_, err := run(ctx, FFmpegPath,
		"-hide_banner", "-loglevel", "error", "-nostdin", "-y",
		"-i", inputPath,
		"-vn",           // drop video
		"-map", "0:a:0", // first audio stream only
		"-ac", "1", // mono
		"-ar", fmt.Sprint(WhisperSampleRate),
		"-c:a", "pcm_s16le",
		outputPath,
	)
	return err
}

// ExtractTemp extracts audio into a new temp file and returns its path plus a
// cleanup func that deletes it. Call cleanup when done, unless you want to keep it.
func ExtractTemp(ctx context.Context, inputPath string) (path string, cleanup func(), err error) {
	f, err := os.CreateTemp("", "captioner-*.wav")
	if err != nil {
		return "", nil, err
	}
	path = f.Name()
	f.Close()
	cleanup = func() { os.Remove(path) }

	if err := Extract(ctx, inputPath, path); err != nil {
		cleanup()
		return "", nil, err
	}
	return path, cleanup, nil
}

// WavPathFor returns inputPath with its extension swapped for .wav,
// e.g. "my.holiday.mp4" -> "my.holiday.wav".
func WavPathFor(inputPath string) string {
	return strings.TrimSuffix(inputPath, filepath.Ext(inputPath)) + ".wav"
}
