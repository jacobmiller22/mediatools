# ExtWiz

**Your Universal Image Converter.**

ExtWiz is a powerful, self-contained command-line tool designed to make image conversion effortless. Whether you need to convert single images or batch process entire directories of assets, ExtWiz handles it with speed and precision.

It's built to be simple, reliable, and portable — no external dependencies, no complex setups. Just a single binary that gets the job done.

## Key Features

*   **Format Conversion**: Seamlessly convert images between various formats like HEIC, JPEG, and PNG.
*   **Batch Processing**: Convert entire directories of images in one go.

## Installation

Currently, you can build ExtWiz from source:

```bash
git clone https://github.com/jacobmiller22/extwiz.git
cd extwiz
go build -o extwiz cmd/extwiz/main.go
# Optional: Move to your path
mv extwiz /usr/local/bin/
```

## Usage

### Simple File Conversion
Convert a single HEIC file to JPEG:

```bash
extwiz -src photo.heic -out photo.jpg
```

### Batch Conversion
Convert an entire folder of HEIC images to JPEGs, maintaining the same filenames:

```bash
extwiz -dir -src ./vacation-photos -out ./vacation-jpgs -src-fmt heic -out-fmt jpg
```

### Full Options

| Flag | Description | Default |
|------|-------------|---------|
| `-src` | Source file or directory path | (Required) |
| `-out` | Output file or directory path | (Required) |
| `-dir` | Toggle directory/batch mode | `false` |
| `-src-fmt` | Filter source files by extension (e.g., `heic`) | (All) |
| `-out-fmt` | Output format (`jpg`, `png`) | `jpg` |
| `-replace-ext` | Replace existing extension with new one | `true` |

## Examples

**Convert all PNGs to JPEGs in the current directory:**
```bash
extwiz -dir -src . -out ./output -src-fmt png -out-fmt jpg
```

**Convert a single image to PNG:**
```bash
extwiz -src profile.jpeg -out profile.png -out-fmt png
```
