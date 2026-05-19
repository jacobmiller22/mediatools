# Auto-Editing Video Shorts CLI Application (Go Edition)

We are building this CLI entirely in **Go** to match the existing `extwiz` project. We will write our own custom wrapper around `ffmpeg` using `os/exec` for maximum control and zero external dependencies.

## High-Level Architecture

The system is designed around a **Project Paradigm** and an **Extensible Pipeline**. The application ingests raw video, normalizes it through a series of transformations, and then applies AI-driven editing workflows to produce the final short.

```mermaid
graph TD
    A[Raw Video] --> B(Project Initialization)
    B --> C{Normalization Pipeline}
    
    subgraph Normalization Phase
        C --> D[Format Normalizer<br/>H.264, 30fps]
        D --> E[Aspect Enforcer<br/>9:16 Crop/Pad]
        E --> F[Proxy Generator<br/>Low-Res for AI]
    end

    F --> G[Normalized Assets<br/>High-Res & Proxy]

    G --> H{AI & Editing Workflow}

    subgraph AI Editing Phase
        H --> I[Audio Extraction]
        I --> J[AI Transcription<br/>Whisper API]
        J --> K[AI Reasoning<br/>Find Highlights / Silence]
        K --> L[FFmpeg Cuts & Edits]
    end

    L --> M[Final Short Video]
```

### 1. The "Project" Workflow
A project is essentially an isolated workspace containing the raw video, intermediate assets, and state metadata.
*   `extwiz shorts init my-recipe --source raw_video.mp4` -> Ingests the raw video.
*   `extwiz shorts normalize my-recipe` -> Runs the cleanup transformations.
*   `extwiz shorts workflow run my-recipe --preset auto-edit` -> Runs the AI editing workflow on the normalized assets.

### 2. Extensible Normalization Pipeline
To make transformations configurable and extendable, we will build a `Pipeline` engine in Go that chains together `Transformation` interfaces. When `normalize` is run, it executes the configured transformations sequentially.

**The Default Normalization Pipeline:**
1.  **Format Normalizer:** Converts any input (HEVC, MOV, etc.) into a standardized, distributable format (e.g., H.264/AAC, constant 30fps).
2.  **9:16 Enforcer:** Crops or pads the video to strictly enforce a vertical 1080x1920 aspect ratio.
3.  **Proxy Generator:** Generates a low-resolution proxy (e.g., 480p) to be used for fast ML analysis, transcript generation, and quick previewing to save compute and cost.

### 3. AI & Editing Workflows
Once normalized, we move to the editing workflows, which will utilize the fast proxy video for analysis and apply final cuts to the high-res standard video:
1.  **Transcription:** Rip the normalized audio and send it to the Whisper API, saving a transcript with precise timestamps.
2.  **Highlight & Silence Detection:** Use the audio and transcript to find dead air (to cut) and highlights (to keep).
3.  **Execution:** Send the final cut list back through our FFmpeg wrapper to produce the fast-paced short.

## Verification Plan

### Automated Tests
- Unit tests for the `Pipeline` engine and `Transformation` interfaces.
- Tests for the `ffmpeg` wrapper to ensure it correctly builds the command strings without executing them.

### Manual Verification
- Initialize a test project with a sample cooking video.
- Run the normalization pipeline and verify the output contains a standard H.264 video, correctly forced to 9:16, alongside a fast proxy video.
