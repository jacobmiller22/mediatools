# Development Guide

## Prerequisites

- Go 1.23+
- Python 3.12+
- `uv` (Python package manager)

## Setting up Python Environment

This project uses `uv` to manage Python dependencies for generating test data.

1.  a `uv` (if not installed):
    ```bash
    curl -LsSf https://astral.sh/uv/install.sh | sh
    ```
2.  Install dependencies:
    ```bash
    uv sync
    ```

## Generating Test Data

To generate the sample images used for functional testing:

```bash
uv run python tests/generate_images.py
```

This will create a `tests/data` directory containing sample JPG, PNG, and HEIC images.

## Running Tests

### Functional Tests

The functionality tests rely on the generated test data.

1.  Generate images (see above).
2.  Run Go tests:
    ```bash
    go test ./tests/...
    ```
