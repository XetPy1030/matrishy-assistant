package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/XetPy1030/matrishy-assistant/internal/audio"
	"github.com/XetPy1030/matrishy-assistant/internal/commands"
	"github.com/XetPy1030/matrishy-assistant/internal/config"
	"github.com/XetPy1030/matrishy-assistant/internal/recognition"
)

func main() {
	fmt.Println("🎙️  Запуск голосового ассистента 'Матришай'...")

	// Загрузка конфигурации
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	// Создание контекста с возможностью отмены
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Обработка сигналов для корректного завершения
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Инициализация компонентов
	recorder, err := audio.NewRecorder(cfg.Audio)
	if err != nil {
		log.Fatalf("Ошибка инициализации аудио-рекордера: %v", err)
	}
	defer recorder.Close()

	wakewordDetector, err := recognition.NewWakeWordDetector(cfg.WakeWord)
	if err != nil {
		log.Fatalf("Ошибка инициализации детектора wake word: %v", err)
	}
	defer wakewordDetector.Close()

	speechRecognizer, err := recognition.NewSpeechRecognizer(cfg.Speech)
	if err != nil {
		log.Fatalf("Ошибка инициализации распознавателя речи: %v", err)
	}
	defer speechRecognizer.Close()

	commandHandler := commands.NewHandler(cfg)

	fmt.Printf("✅ Ассистент готов к работе! Скажите '%s' для активации.\\n", cfg.WakeWord.Phrase)

	// Основной цикл работы
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				// Ожидание wake word
				audioData, err := recorder.Record(ctx)
				if err != nil {
					log.Printf("Ошибка записи аудио: %v", err)
					continue
				}

				if wakewordDetector.Detect(audioData) {
					fmt.Println("🔊 Wake word обнаружен! Слушаю команду...")

					// Запись команды
					commandAudio, err := recorder.RecordCommand(ctx)
					if err != nil {
						log.Printf("Ошибка записи команды: %v", err)
						continue
					}

					// Распознавание речи
					text, err := speechRecognizer.Recognize(commandAudio)
					if err != nil {
						log.Printf("Ошибка распознавания: %v", err)
						fmt.Println("❌ Не удалось распознать команду")
						continue
					}

					fmt.Printf("📝 Распознано: '%s'\\n", text)

					// Выполнение команды
					if err := commandHandler.Execute(text); err != nil {
						log.Printf("Ошибка выполнения команды: %v", err)
						fmt.Println("❌ Не удалось выполнить команду")
					} else {
						fmt.Println("✅ Команда выполнена")
					}
				}
			}
		}
	}()

	// Ожидание сигнала завершения
	<-sigChan
	fmt.Println("\\n🛑 Завершение работы ассистента...")
	cancel()
}
