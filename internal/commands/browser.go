package commands

import (
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
)

// BrowserCommands содержит команды для работы с браузером
type BrowserCommands struct{}

// NewBrowserCommands создает новый набор команд браузера
func NewBrowserCommands() *BrowserCommands {
	return &BrowserCommands{}
}

// OpenBrowser открывает браузер с указанным URL
func (b *BrowserCommands) OpenBrowser(urlStr string) error {
	if urlStr == "" {
		// Открываем домашнюю страницу браузера
		urlStr = "about:blank"
	}

	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", urlStr)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", urlStr)
	case "darwin":
		cmd = exec.Command("open", urlStr)
	default:
		return fmt.Errorf("неподдерживаемая платформа: %s", runtime.GOOS)
	}

	fmt.Printf("🌐 Открываю браузер: %s\\n", urlStr)
	return cmd.Start()
}

// SearchWeb выполняет поиск в интернете
func (b *BrowserCommands) SearchWeb(query string) error {
	if query == "" {
		return fmt.Errorf("пустой поисковый запрос")
	}

	// Используем Google для поиска
	searchURL := "https://www.google.com/search?q=" + url.QueryEscape(query)

	fmt.Printf("🔍 Ищу в интернете: %s\\n", query)
	return b.OpenBrowser(searchURL)
}

// OpenYouTube открывает YouTube с поиском
func (b *BrowserCommands) OpenYouTube(query string) error {
	var urlStr string

	if query == "" {
		urlStr = "https://youtube.com"
	} else {
		urlStr = "https://www.youtube.com/results?search_query=" + url.QueryEscape(query)
	}

	fmt.Printf("📺 Открываю YouTube: %s\\n", query)
	return b.OpenBrowser(urlStr)
}
