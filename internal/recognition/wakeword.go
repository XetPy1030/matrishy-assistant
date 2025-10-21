package recognition

import (
	"strings"

	"github.com/XetPy1030/matrishy-assistant/internal/config"
)

// WakeWordDetector детектирует wake word
type WakeWordDetector struct {
	config config.WakeWordConfig
	phrase string
	// Здесь можно добавить поддержку Porcupine или другой библиотеки
}

// NewWakeWordDetector создает новый детектор
func NewWakeWordDetector(cfg config.WakeWordConfig) (*WakeWordDetector, error) {
	// В продакшн версии здесь будет инициализация Porcupine или другой wake word engine
	// Для демо используем упрощенную версию

	return &WakeWordDetector{
		config: cfg,
		phrase: strings.ToLower(cfg.Phrase),
	}, nil
}

// Detect проверяет наличие wake word в аудио
func (w *WakeWordDetector) Detect(audioData []int16) bool {
	// Упрощенная реализация для демо
	// В реальной версии здесь будет использоваться Porcupine или аналог

	// Простой энергетический детектор для примера
	var energy float64
	for _, sample := range audioData {
		energy += float64(sample * sample)
	}
	energy /= float64(len(audioData))

	// Если энергия превышает порог, считаем что wake word обнаружен
	// В реальности нужна полноценная модель
	return energy > float64(w.config.Threshold*10000)
}

// Close закрывает детектор
func (w *WakeWordDetector) Close() error {
	// Освобождение ресурсов
	return nil
}
