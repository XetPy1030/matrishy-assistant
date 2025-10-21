package commands

import (
	"fmt"
	"strings"

	"github.com/XetPy1030/matrishy-assistant/internal/config"
)

// Handler обрабатывает голосовые команды
type Handler struct {
	config  *config.Config
	browser *BrowserCommands
	system  *SystemCommands
}

// NewHandler создает новый обработчик команд
func NewHandler(cfg *config.Config) *Handler {
	return &Handler{
		config:  cfg,
		browser: NewBrowserCommands(),
		system:  NewSystemCommands(),
	}
}

// Execute выполняет команду на основе распознанного текста
func (h *Handler) Execute(text string) error {
	text = strings.ToLower(strings.TrimSpace(text))

	if text == "" {
		return fmt.Errorf("пустая команда")
	}

	// Команды браузера
	if contains(text, "открой браузер", "открыть браузер", "запусти браузер") {
		return h.browser.OpenBrowser("")
	}

	if contains(text, "открой гугл", "открыть гугл", "запусти гугл") {
		return h.browser.OpenBrowser("https://google.com")
	}

	if contains(text, "открой ютуб", "открыть ютуб", "запусти ютуб") {
		return h.browser.OpenBrowser("https://youtube.com")
	}

	if contains(text, "открой вконтакте", "открыть вконтакте", "вк") {
		return h.browser.OpenBrowser("https://vk.com")
	}

	// Команды времени
	if contains(text, "сколько времени", "который час", "какое время") {
		return h.system.TellTime()
	}

	// Команды даты
	if contains(text, "какая дата", "какое число", "какой день") {
		return h.system.TellDate()
	}

	// Системные команды
	if contains(text, "открой калькулятор", "запусти калькулятор") {
		return h.system.OpenCalculator()
	}

	if contains(text, "открой блокнот", "запусти блокнот", "открой текстовый редактор") {
		return h.system.OpenNotepad()
	}

	if contains(text, "открой проводник", "открой файловый менеджер", "открой файлы") {
		return h.system.OpenFileManager()
	}

	if contains(text, "громкость вверх", "громче", "прибавь звук") {
		return h.system.VolumeUp()
	}

	if contains(text, "громкость вниз", "тише", "убавь звук") {
		return h.system.VolumeDown()
	}

	if contains(text, "выключи звук", "отключи звук", "заглуши") {
		return h.system.Mute()
	}

	// Команды поиска
	if contains(text, "найди в интернете", "поищи в интернете", "найди информацию") {
		query := extractSearchQuery(text)
		if query != "" {
			return h.browser.SearchWeb(query)
		}
	}

	// Команда выхода
	if contains(text, "спасибо", "закройся", "выход", "пока") {
		fmt.Println("👋 До свидания!")
		return nil
	}

	return fmt.Errorf("неизвестная команда: '%s'", text)
}

// contains проверяет наличие любой из подстрок в тексте
func contains(text string, substrings ...string) bool {
	for _, substr := range substrings {
		if strings.Contains(text, substr) {
			return true
		}
	}
	return false
}

// extractSearchQuery извлекает поисковый запрос из команды
func extractSearchQuery(text string) string {
	prefixes := []string{
		"найди в интернете",
		"поищи в интернете",
		"найди информацию о",
		"найди информацию про",
		"поищи",
		"найди",
	}

	for _, prefix := range prefixes {
		if strings.HasPrefix(text, prefix) {
			query := strings.TrimSpace(strings.TrimPrefix(text, prefix))
			return query
		}
	}

	return ""
}
