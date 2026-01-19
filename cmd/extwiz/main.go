package main

import (
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/gen2brain/heic"
)

func main() {
	var (
		srcPath    string
		outPath    string
		srcFormat  string
		outFormat  string
		replaceExt bool
		isDir      bool
	)

	flag.StringVar(&srcPath, "src", "", "Source file or directory path")
	flag.StringVar(&outPath, "out", "", "Output file or directory path")
	flag.StringVar(&srcFormat, "src-fmt", "", "Source file extension to filter by (e.g. 'heic')")
	flag.StringVar(&outFormat, "out-fmt", "jpg", "Output format (e.g. 'jpg', 'png')")
	flag.BoolVar(&replaceExt, "replace-ext", true, "Replace file extension in output filename")
	flag.BoolVar(&isDir, "dir", false, "Treat source and output as directories")

	flag.Parse()

	if srcPath == "" || outPath == "" {
		flag.Usage()
		os.Exit(1)
	}

	// Register HEIC decoder (jpeg and png are registered by import)
	// gen2brain/heic registers itself in init()

	if isDir {
		if err := processDirectory(srcPath, outPath, srcFormat, outFormat, replaceExt); err != nil {
			fmt.Fprintf(os.Stderr, "Error processing directory: %v\n", err)
			os.Exit(1)
		}
	} else {
		if err := processFile(srcPath, outPath, outFormat); err != nil {
			fmt.Fprintf(os.Stderr, "Error processing file: %v\n", err)
			os.Exit(1)
		}
	}
}

func processFile(src, out, outFmt string) error {
	f, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer f.Close()

	// Decode image
	// image.Decode will automatically detect format if registered
	// heic doesn't register with image.RegisterFormat by default in some versions,
	// but the library documentation says "Package heic implements an HEIC image decoder", so typically it does.
	// However, looking at the library, it might need specific handling or just standard image.Decode
	// Actually, looking at gen2brain/heic, it does register "heic" format globally.
	img, _, err := image.Decode(f)
	if err != nil {
		// Fallback or specific check? standard Decode should work if it obeys the interface.
		// If not, we might need heic.Decode(f).
		// Let's try standard Decode first.
		return fmt.Errorf("failed to decode image: %w", err)
	}

	// Create output file
	outFile, err := os.Create(out)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	// Encode to output format
	switch strings.ToLower(outFmt) {
	case "jpg", "jpeg":
		if err := jpeg.Encode(outFile, img, &jpeg.Options{Quality: 90}); err != nil {
			return fmt.Errorf("failed to encode jpeg: %w", err)
		}
	case "png":
		if err := png.Encode(outFile, img); err != nil {
			return fmt.Errorf("failed to encode png: %w", err)
		}
	default:
		return fmt.Errorf("unsupported output format: %s", outFmt)
	}

	return nil
}

func processDirectory(srcDir, outDir, srcFmt, outFmt string, replaceExt bool) error {
	// Ensure output directory exists
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	return filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		// Filter by extension if specified
		ext := strings.ToLower(filepath.Ext(path))
		if srcFmt != "" {
			targetExt := srcFmt
			if !strings.HasPrefix(targetExt, ".") {
				targetExt = "." + targetExt
			}
			if ext != strings.ToLower(targetExt) {
				return nil
			}
		}

		// Determine output filename
		relPath, err := filepath.Rel(srcDir, path)
		if err != nil {
			return fmt.Errorf("failed to get relative path: %w", err)
		}

		outName := relPath
		if replaceExt {
			outName = strings.TrimSuffix(relPath, filepath.Ext(relPath)) + "." + outFmt
		} else {
			// "replaces (or adds) file extensions" - logical interpretation:
			// if replace is false, we append? Or just keep original?
			// User requirement: "Boolean flag that replaces (or adds) file extensions. Defaults to True"
			// If false, probably means append? e.g. image.heic.jpg?
			// Or maybe it means "don't change the base name, but we HAVE to change the extension to match the actual format"
			// Actually, if we convert to JPG, the file IS a JPG. naming it .heic would be misleading.
			// Let's assume "adds" means `image.heic.jpg`.
			outName = relPath + "." + outFmt
		}

		// Handle subdirectories in output
		destPath := filepath.Join(outDir, outName)
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return fmt.Errorf("failed to create subdir: %w", err)
		}

		fmt.Printf("Converting %s to %s...\n", path, destPath)
		if err := processFile(path, destPath, outFmt); err != nil {
			fmt.Printf("Error converting %s: %v\n", path, err)
			// Continue processing other files? Yes.
		}

		return nil
	})
}
