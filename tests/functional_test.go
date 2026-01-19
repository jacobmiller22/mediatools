package tests

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// binPath is the path to the compiled binary
var binPath string

func TestMain(m *testing.M) {
	// Compile the binary once
	// We assume we are in the root of the project or tests dir.
	// Let's find the absolute path to the project root.
	root, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	// If running from tests/, go up one
	if filepath.Base(root) == "tests" {
		root = filepath.Dir(root)
	} else if !strings.HasSuffix(root, "extwiz") {
		// Try to find go.mod
		if _, err := os.Stat(filepath.Join(root, "go.mod")); os.IsNotExist(err) {
			// Fallback or assume we are in root if not tests
		}
	}

	binPath = filepath.Join(os.TempDir(), "extwiz-test-bin")
	cmd := exec.Command("go", "build", "-o", binPath, "./cmd/extwiz")
	cmd.Dir = root // Force build from root
	if out, err := cmd.CombinedOutput(); err != nil {
		panic("failed to build binary: " + string(out))
	}
	defer os.Remove(binPath)

	os.Exit(m.Run())
}

func runCLI(args ...string) (string, error) {
	cmd := exec.Command(binPath, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}

func TestConvertFile(t *testing.T) {
	src := "data/sample.jpg"
	out := filepath.Join(os.TempDir(), "out.png")
	defer os.Remove(out)

	if _, err := os.Stat(src); os.IsNotExist(err) {
		t.Skipf("Test data not found at %s. Run 'uv run python tests/generate_images.py' first.", src)
	}

	output, err := runCLI("-src", src, "-out", out, "-out-fmt", "png")
	if err != nil {
		t.Fatalf("CLI failed: %v\nOutput: %s", err, output)
	}

	if _, err := os.Stat(out); os.IsNotExist(err) {
		t.Errorf("Output file not created")
	}
}

func TestConvertHeic(t *testing.T) {
	src := "data/sample.heic"
	out := filepath.Join(os.TempDir(), "heic_out.jpg")
	defer os.Remove(out)

	if _, err := os.Stat(src); os.IsNotExist(err) {
		t.Skip("HEIC sample not found")
	}

	output, err := runCLI("-src", src, "-out", out, "-out-fmt", "jpg")
	if err != nil {
		t.Fatalf("CLI failed: %v\nOutput: %s", err, output)
	}

	if _, err := os.Stat(out); os.IsNotExist(err) {
		t.Errorf("Output file not created")
	}
}

func TestDirectoryProcessing(t *testing.T) {
	srcDir := "data"
	outDir := filepath.Join(os.TempDir(), "out_dir")
	defer os.RemoveAll(outDir)

	if _, err := os.Stat("data/sample.jpg"); os.IsNotExist(err) {
		t.Skip("Test data not found")
	}

	// Run directory conversion: jpg -> png
	output, err := runCLI("-src", srcDir, "-out", outDir, "-dir", "-src-fmt", "jpg", "-out-fmt", "png")
	if err != nil {
		t.Fatalf("CLI failed: %v\nOutput: %s", err, output)
	}

	// Check if simple file exists
	expected := filepath.Join(outDir, "sample.png")
	if _, err := os.Stat(expected); os.IsNotExist(err) {
		t.Errorf("Expected output file %s does not exist", expected)
	}

	// Check recursive file
	expectedNested := filepath.Join(outDir, "subdir", "nested", "nested_sample.png")
	if _, err := os.Stat(expectedNested); os.IsNotExist(err) {
		t.Errorf("Expected nested output file %s does not exist", expectedNested)
	}
}
