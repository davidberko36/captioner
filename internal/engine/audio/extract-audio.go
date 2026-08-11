package audio

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

/*
Since we are using os/exec, what if we created methods that essentially
handled the whole interaction with ffmpeg and then called that in the gui
*/

// for want of a better name
//arguments would be the input file, output path, ffmpeg maybe
/*should return a path to a .wav file that would be created temporarily (file to be deleted at the end of entire workflow unless user chooses to keep it)

 */
// ffmpeg command for extracting audio - ffmpeg -i input.mp4 -vn -acodec pcm_s16le output.aac

// configure stderr later. Understand this better.

func PullAudio(inputPath string) (string, error){
	before,_,_ := strings.Cut(inputPath, ".")// only works if there's only one dot in the file name. To be modified
	outputPath := before + ".wav"
	cmd := exec.Command("ffmpeg", "-i", inputPath, "-vn", "acodec", "pcm_s16le", outputPath) // the ffmpeg command for extracting audio
	var stderr bytes.Buffer

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("ffmpeg: %w - %s", err, stderr.String()) 
	}
	return outputPath, nil
}


