package main

import (
	"context"
	"encoding/base64"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/bornholm/genai/llm"
	"github.com/bornholm/genai/llm/provider"
	_ "github.com/bornholm/genai/llm/provider/all"
	"github.com/bornholm/genai/llm/provider/env"
)

var (
	envFile    string
	styleFile  string
	bandFile   string
	lyricsFile string
	bpm        int
	duration   time.Duration
	outputFile string
	title      string
)

func init() {
	flag.StringVar(&envFile, "env-file", ".env", "client configuration environment file")
	flag.StringVar(&styleFile, "s", "", "music style description file (optional)")
	flag.StringVar(&bandFile, "b", "", "band composition file (optional)")
	flag.StringVar(&lyricsFile, "l", "", "lyrics file (optional)")
	flag.IntVar(&bpm, "bpm", 120, "target BPM")
	flag.DurationVar(&duration, "d", 3*time.Minute, "track duration (e.g., 3m, 2m30s)")
	flag.StringVar(&outputFile, "o", "", "output wav file (default: track_<timestamp>.wav)")
}

func readFile(path string) string {
	if path == "" {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("[WARN] could not read file %s: %v", path, err)
		return ""
	}
	return strings.TrimSpace(string(data))
}

func buildPrompt(style, band, lyrics string, bpm int, duration time.Duration) string {
	var sections []string

	if style != "" {
		sections = append(sections, fmt.Sprintf("## General style\n\n%s", style))
	}

	if band != "" {
		sections = append(sections, fmt.Sprintf("## Band line up\n\n%s", band))
	}

	if lyrics != "" {
		sections = append(sections, fmt.Sprintf("## Lyrics\n\n%s", lyrics))
	}

	durationMin := int(duration.Minutes())
	sections = append(sections, fmt.Sprintf("## Duration & rythm\n\nMake it %d minutes long.\n\n%d BPM", durationMin, bpm))

	return strings.Join(sections, "\n\n")
}

func main() {
	flag.Parse()

	ctx := context.Background()

	client, err := provider.Create(ctx, env.With("MGEN_", envFile))
	if err != nil {
		log.Fatalf("[FATAL] %+v", err)
	}

	style := readFile(styleFile)
	band := readFile(bandFile)
	lyrics := readFile(lyricsFile)

	prompt := buildPrompt(style, band, lyrics, bpm, duration)

	log.Printf("[PROMPT]\n\n%s", prompt)

	log.Println("[INFO] Requesting audio generation from google/lyria-3-pro-preview...")

	outputPath := outputFile
	if outputPath == "" {
		outputPath = fmt.Sprintf("track_%d.wav", time.Now().Unix())
	}

	stream, err := client.ChatCompletionStream(ctx,
		llm.WithMessages(
			llm.NewMessage(llm.RoleUser, prompt),
		),
		llm.WithModalities("text", "audio"),
		llm.WithAudioOutput("", "wav"),
	)
	if err != nil {
		log.Fatalf("[FATAL] %+v", err)
	}

	var audioChunks []string
	var transcriptChunks []string

	fmt.Print("[AI] ")

	for chunk := range stream {
		if err := chunk.Error(); err != nil {
			log.Printf("[ERROR] %v", err)
			continue
		}

		if delta := chunk.Delta(); delta != nil {
			if content := delta.Content(); content != "" {
				fmt.Print(content)
			}

			if audioDelta, ok := delta.(interface{ AudioData() string }); ok {
				if data := audioDelta.AudioData(); data != "" {
					audioChunks = append(audioChunks, data)
				}
			}
			if audioDelta, ok := delta.(interface{ Transcript() string }); ok {
				if transcript := audioDelta.Transcript(); transcript != "" {
					transcriptChunks = append(transcriptChunks, transcript)
				}
			}
		}

		if chunk.IsComplete() {
			fmt.Println()

			if len(audioChunks) > 0 {
				fullAudio, err := base64.StdEncoding.DecodeString(
					strings.Join(audioChunks, ""))
				if err != nil {
					log.Printf("[ERROR] Failed to decode audio: %v", err)
				} else {
					err = os.WriteFile(outputPath, fullAudio, 0644)
					if err != nil {
						log.Printf("[ERROR] Failed to write audio file: %v", err)
					} else {
						log.Printf("[INFO] Audio saved to %s (%d bytes)", outputPath, len(fullAudio))
					}
				}
			}

			if len(transcriptChunks) > 0 {
				fmt.Printf("[TRANSCRIPT] %s\n", strings.Join(transcriptChunks, ""))
			}

			if usage := chunk.Usage(); usage != nil {
				log.Printf("[USAGE] %d total tokens", usage.TotalTokens())
			}
		}
	}
}
