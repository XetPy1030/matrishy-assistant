# Makefile для голосового ассистента Матришай

BINARY_NAME=matrishay
MAIN_PATH=./cmd/assistant
BUILD_DIR=./build

# Определение ОС
ifeq ($(OS),Windows_NT)
    BINARY_EXT=.exe
    RM=del /Q
    RMDIR=rmdir /S /Q
else
    BINARY_EXT=
    RM=rm -f
    RMDIR=rm -rf
endif

.PHONY: all build run clean test install-deps download-model help

all: build

## build: Собрать проект
build:
	@echo "🔨 Сборка проекта..."
	@go build -o $(BUILD_DIR)/$(BINARY_NAME)$(BINARY_EXT) $(MAIN_PATH)
	@echo "✅ Сборка завершена: $(BUILD_DIR)/$(BINARY_NAME)$(BINARY_EXT)"

## run: Запустить ассистента
run:
	@echo "🚀 Запуск ассистента..."
	@go run $(MAIN_PATH)/main.go

## clean: Очистить собранные файлы
clean:
	@echo "🧹 Очистка..."
	@$(RMDIR) $(BUILD_DIR) 2>/dev/null || true
	@echo "✅ Очистка завершена"

## test: Запустить тесты
test:
	@echo "🧪 Запуск тестов..."
	@go test -v ./...

## install-deps: Установить зависимости
install-deps:
	@echo "📦 Установка зависимостей Go..."
	@go mod download
	@go mod tidy
	@echo "✅ Зависимости установлены"

## download-model: Скачать модель Vosk (Linux/macOS)
download-model:
	@echo "📥 Скачивание модели Vosk для русского языка..."
	@mkdir -p ~/.voice-assistant/models
	@cd ~/.voice-assistant/models && \\
		wget -q --show-progress https://alphacephei.com/vosk/models/vosk-model-small-ru-0.22.zip && \\
		unzip -q vosk-model-small-ru-0.22.zip && \\
		rm vosk-model-small-ru-0.22.zip
	@echo "✅ Модель скачана в ~/.voice-assistant/models/"

## install-portaudio-linux: Установить PortAudio на Linux
install-portaudio-linux:
	@echo "📦 Установка PortAudio (требуется sudo)..."
	@sudo apt-get update
	@sudo apt-get install -y portaudio19-dev alsa-utils libasound2-dev
	@echo "✅ PortAudio установлен"

## install-portaudio-mac: Установить PortAudio на macOS
install-portaudio-mac:
	@echo "📦 Установка PortAudio через Homebrew..."
	@brew install portaudio
	@echo "✅ PortAudio установлен"

## build-linux: Кросс-компиляция для Linux
build-linux:
	@echo "🐧 Сборка для Linux..."
	@GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(MAIN_PATH)
	@echo "✅ Сборка для Linux завершена"

## build-windows: Кросс-компиляция для Windows
build-windows:
	@echo "🪟 Сборка для Windows..."
	@GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(MAIN_PATH)
	@echo "✅ Сборка для Windows завершена"

## build-mac: Кросс-компиляция для macOS
build-mac:
	@echo "🍎 Сборка для macOS..."
	@GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(MAIN_PATH)
	@GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(MAIN_PATH)
	@echo "✅ Сборка для macOS завершена"

## build-all: Собрать для всех платформ
build-all: build-linux build-windows build-mac
	@echo "✅ Сборка для всех платформ завершена"

## help: Показать эту справку
help:
	@echo "Доступные команды:"
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

.DEFAULT_GOAL := help