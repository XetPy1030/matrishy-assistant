package recognition

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/XetPy1030/matrishy-assistant/internal/config"

	vosk "github.com/alphacep/vosk-api/go"
)

// SpeechRecognizer распознает речь
type SpeechRecognizer struct {
	config config.SpeechConfig
	model  *vosk.VoskModel
}

// NewSpeechRecognizer создает новый распознаватель
func NewSpeechRecognizer(cfg config.SpeechConfig) (*SpeechRecognizer, error) {
	// Проверка наличия модели
	if _, err := os.Stat(cfg.ModelPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("модель не найдена по пути %s. Скачайте модель с https://alphacephei.com/vosk/models", cfg.ModelPath)
	}

	vosk.SetLogLevel(-1) // Отключаем лишние логи

	model, err := vosk.NewModel(cfg.ModelPath)
	if err != nil {
		return nil, fmt.Errorf("загрузка модели: %w", err)
	}

	return &SpeechRecognizer{
		config: cfg,
		model:  model,
	}, nil
}

// Recognize распознает текст из аудио
func (s *SpeechRecognizer) Recognize(audioData []int16) (string, error) {
	recognizer, err := vosk.NewRecognizer(s.model, s.config.SampleRate)
	if err != nil {
		return "", fmt.Errorf("создание распознавателя: %w", err)
	}
	defer recognizer.Free()

	recognizer.SetWords(1)

	// Конвертируем int16 в bytes
	audioBytes := int16ToBytes(audioData)

	// Передаем аудио в распознаватель
	recognizer.AcceptWaveform(audioBytes)

	// Получаем результат
	resultJSON := recognizer.FinalResult()

	var result struct {
		Text string `json:"text"`
	}

	if err := json.Unmarshal(resultJSON, &result); err != nil {
		return "", fmt.Errorf("парсинг результата: %w", err)
	}

	return result.Text, nil
}

// Close закрывает распознаватель
func (s *SpeechRecognizer) Close() error {
	if s.model != nil {
		s.model.Free()
	}
	return nil
}

// int16ToBytes конвертирует int16 слайс в bytes
func int16ToBytes(data []int16) []byte {
	result := make([]byte, len(data)*2)
	for i, v := range data {
		result[i*2] = byte(v)
		result[i*2+1] = byte(v >> 8)
	}
	return result
}
