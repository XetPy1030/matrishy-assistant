package config

import (
	"os"
	"path/filepath"
)

// Config содержит все настройки приложения
type Config struct {
	Audio    AudioConfig
	WakeWord WakeWordConfig
	Speech   SpeechConfig
}

// AudioConfig настройки аудио
type AudioConfig struct {
	SampleRate     int
	Channels       int
	FrameSize      int
	BufferDuration int // миллисекунды
}

// WakeWordConfig настройки wake word
type WakeWordConfig struct {
	Phrase    string
	ModelPath string
	Threshold float32
}

// SpeechConfig настройки распознавания речи
type SpeechConfig struct {
	ModelPath  string
	Language   string
	SampleRate float64
}

// Load загружает конфигурацию
func Load() (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}

	modelsDir := filepath.Join(homeDir, ".voice-assistant", "models")

	return &Config{
		Audio: AudioConfig{
			SampleRate:     16000,
			Channels:       1,
			FrameSize:      512,
			BufferDuration: 1000,
		},
		WakeWord: WakeWordConfig{
			Phrase:    "матришай",
			ModelPath: filepath.Join(modelsDir, "wakeword"),
			Threshold: 0.5,
		},
		Speech: SpeechConfig{
			ModelPath:  filepath.Join(modelsDir, "vosk-model-small-ru-0.22"),
			Language:   "ru-RU",
			SampleRate: 16000,
		},
	}, nil
}
