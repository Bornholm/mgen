# mgen - CLI Music Generator

CLI tool to generate music tracks using AI (google/lyria-3-pro-preview via OpenRouter).

## Installation

```bash
go build -o bin/mgen ./cmd/mgen
```

## Usage

```bash
./bin/mgen [options]
```

### Options

| Flag        | Description                      | Default                |
| ----------- | -------------------------------- | ---------------------- |
| `-s`        | Music style description file     | instrumental ambient   |
| `-b`        | Band composition file            | standard rock band     |
| `-l`        | Lyrics file                      | (instrumental)         |
| `-bpm`      | Target BPM                       | 120                    |
| `-d`        | Track duration (e.g., 3m, 2m30s) | 3m0s                   |
| `-o`        | Output wav file                  | track\_<timestamp>.wav |
| `-env-file` | Environment config file          | .env                   |

### Examples

Minimal (instrumental, 3 minutes):

```bash
./bin/mgen
```

With custom BPM and duration:

```bash
./bin/mgen -bpm 140 -d 4m
```

With style file:

```bash
./bin/mgen -s style.txt -o my-track.wav
```

With lyrics:

```bash
./bin/mgen -l lyrics.txt -t "My Song Title"
```

Full example:

```bash
./bin/mgen -s style.txt -b band.txt -l lyrics.txt -bpm 130 -d 2m30s -o output.wav -t "Epic Rock Anthem"
```

## Input File Format

All input files (style, band, lyrics) are simple text files.

### style.txt (optional)

Describe the musical style, instruments, mood, etc.

### band.txt (optional)

Describe the band lineup/instruments.

### lyrics.txt (optional)

The song lyrics.

## Environment Configuration

Create a `.env` file with your OpenRouter credentials:

```
MGEN_CHAT_COMPLETION_PROVIDER=openrouter
MGEN_CHAT_COMPLETION_OPENROUTER_API_KEY=sk-or-v1-...
MGEN_CHAT_COMPLETION_OPENROUTER_BASE_URL=https://openrouter.ai/api/v1
MGEN_CHAT_COMPLETION_MODEL=google/lyria-3-pro-preview
```

Or use an existing env file:

```bash
./bin/mgen -env-file /path/to/.env
```

## Output

Generates a WAV file named `track_<timestamp>.wav` by default, or as specified with `-o`.

## Requirements

- Go 1.25+
- OpenRouter API key with access to google/lyria-3-pro-preview
