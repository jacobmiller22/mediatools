package shorts

import (
	"fmt"
	"path/filepath"
)

func RunWorkflow(projectName, preset string) error {
	state, err := LoadProjectState(projectName)
	if err != nil {
		return fmt.Errorf("failed to load project state: %w", err)
	}

	ffmpeg := NewFFmpegWrapper()

	switch preset {
	case "auto-edit":
		return runAutoEditWorkflow(state, ffmpeg)
	default:
		return fmt.Errorf("unknown preset: %s", preset)
	}
}

func runAutoEditWorkflow(state *ProjectState, ffmpeg *FFmpegWrapper) error {
	fmt.Printf("Starting 'auto-edit' workflow for project '%s'...\n", state.Name)

	videoPath := filepath.Join(state.Name, state.SourceFile)
	
	// Step 1: Extract Audio
	if state.AudioFile == "" {
		fmt.Println("[1/2] Extracting audio...")
		audioOut := filepath.Join(state.Name, "extracted_audio.mp3")
		err := ffmpeg.ExtractAudio(videoPath, audioOut)
		if err != nil {
			return fmt.Errorf("audio extraction failed: %w", err)
		}
		state.AudioFile = "extracted_audio.mp3"
		saveProjectState(state.Name, state)
		fmt.Println("Audio extracted successfully.")
	} else {
		fmt.Println("[1/2] Audio already extracted, skipping.")
	}

	// Step 2: Silence Removal
	if state.OutputFile == "" {
		fmt.Println("[2/2] Removing silence (running basic pass-through)...")
		videoOut := filepath.Join(state.Name, "edited_output.mp4")
		err := ffmpeg.RemoveSilence(videoPath, videoOut)
		if err != nil {
			return fmt.Errorf("silence removal failed: %w", err)
		}
		state.OutputFile = "edited_output.mp4"
		saveProjectState(state.Name, state)
		fmt.Println("Silence removal completed.")
	} else {
		fmt.Println("[2/2] Video already processed, skipping.")
	}

	fmt.Println("Workflow 'auto-edit' completed successfully!")
	return nil
}
