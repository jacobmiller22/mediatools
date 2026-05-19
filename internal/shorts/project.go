package shorts

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

type ProjectState struct {
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	SourceFile string   `json:"source_file"`
	AudioFile  string   `json:"audio_file,omitempty"`
	Transcript string   `json:"transcript,omitempty"`
	OutputFile string   `json:"output_file,omitempty"`
}

func InitProject(projectName, sourcePath string) error {
	if _, err := os.Stat(projectName); !os.IsNotExist(err) {
		return fmt.Errorf("project directory '%s' already exists", projectName)
	}

	if err := os.MkdirAll(projectName, 0755); err != nil {
		return fmt.Errorf("failed to create project directory: %w", err)
	}

	srcFile, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer srcFile.Close()

	ext := filepath.Ext(sourcePath)
	destPath := filepath.Join(projectName, "raw"+ext)
	destFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, srcFile); err != nil {
		return fmt.Errorf("failed to copy video file: %w", err)
	}

	state := ProjectState{
		Name:       projectName,
		CreatedAt:  time.Now(),
		SourceFile: "raw" + ext,
	}

	return saveProjectState(projectName, &state)
}

func LoadProjectState(projectName string) (*ProjectState, error) {
	statePath := filepath.Join(projectName, "project.json")
	data, err := os.ReadFile(statePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read project state: %w", err)
	}

	var state ProjectState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("failed to unmarshal project state: %w", err)
	}

	return &state, nil
}

func saveProjectState(projectName string, state *ProjectState) error {
	statePath := filepath.Join(projectName, "project.json")
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal project state: %w", err)
	}

	if err := os.WriteFile(statePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write project state: %w", err)
	}

	return nil
}
