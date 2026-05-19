package shorts

import (
	"bytes"
	"fmt"
	"os/exec"
)

type FFmpegWrapper struct {
	BinaryPath string
}

func NewFFmpegWrapper() *FFmpegWrapper {
	return &FFmpegWrapper{
		BinaryPath: "ffmpeg",
	}
}

func (f *FFmpegWrapper) run(args ...string) error {
	cmd := exec.Command(f.BinaryPath, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg error: %v\noutput: %s", err, stderr.String())
	}
	return nil
}

// ExtractAudio extracts the audio track from a video file into an mp3 file.
func (f *FFmpegWrapper) ExtractAudio(videoPath, outputPath string) error {
	// ffmpeg -i video.mp4 -q:a 0 -map a audio.mp3
	return f.run("-y", "-i", videoPath, "-q:a", "0", "-map", "a", outputPath)
}

// RemoveSilence is a placeholder for the silence removal logic.
// Implementing full silence removal purely in Go requires running silencedetect,
// parsing the stderr, and then running a complex filter_complex to trim and concat.
// For now, this just acts as a pass-through or basic fast-forward (placeholder).
func (f *FFmpegWrapper) RemoveSilence(videoPath, outputPath string) error {
	fmt.Println("Note: Silence removal is complex and currently a placeholder.")
	// Placeholder: just copy for now
	return f.run("-y", "-i", videoPath, "-c", "copy", outputPath)
}
