package audio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// ErrNoAudio is returned when the input has no audio stream to caption.
var ErrNoAudio = errors.New("input has no audio stream")

// Info describes the first audio stream of a media file.
type Info struct {
	SampleRate int
	Channels   int
	Codec      string
	Duration   time.Duration // whole file; zero if ffprobe couldn't tell
}

type probeOutput struct {
	Streams []struct {
		CodecName  string `json:"codec_name"`
		SampleRate string `json:"sample_rate"` // ffprobe reports this as a string
		Channels   int    `json:"channels"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

// Probe inspects inputPath with ffprobe. It returns ErrNoAudio if the file is
// readable media but has no audio, so callers can reject it before doing work.
func Probe(ctx context.Context, inputPath string) (Info, error) {
	out, err := run(ctx, FFprobePath,
		"-v", "error",
		"-select_streams", "a:0",
		"-show_entries", "stream=codec_name,sample_rate,channels:format=duration",
		"-of", "json",
		inputPath,
	)
	if err != nil {
		return Info{}, err
	}
	return parseProbe(out)
}

func parseProbe(data []byte) (Info, error) {
	var p probeOutput
	if err := json.Unmarshal(data, &p); err != nil {
		return Info{}, fmt.Errorf("ffprobe: bad json: %w", err)
	}
	if len(p.Streams) == 0 {
		return Info{}, ErrNoAudio
	}
	s := p.Streams[0]
	info := Info{Channels: s.Channels, Codec: s.CodecName}
	info.SampleRate, _ = strconv.Atoi(s.SampleRate)
	if secs, err := strconv.ParseFloat(p.Format.Duration, 64); err == nil {
		info.Duration = time.Duration(secs * float64(time.Second))
	}
	return info, nil
}
