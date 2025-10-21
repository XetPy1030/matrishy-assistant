package commands

import (
	"fmt"
	"os/exec"
	"runtime"
	"time"
)

// SystemCommands содержит системные команды
type SystemCommands struct{}

// NewSystemCommands создает новый набор системных команд
func NewSystemCommands() *SystemCommands {
	return &SystemCommands{}
}

// TellTime сообщает текущее время
func (s *SystemCommands) TellTime() error {
	now := time.Now()
	timeStr := now.Format("15:04")
	fmt.Printf("🕐 Сейчас %s\\n", timeStr)
	return nil
}

// TellDate сообщает текущую дату
func (s *SystemCommands) TellDate() error {
	now := time.Now()
	dateStr := now.Format("02 January 2006")
	weekday := translateWeekday(now.Weekday().String())
	fmt.Printf("📅 Сегодня %s, %s\\n", weekday, dateStr)
	return nil
}

// OpenCalculator открывает калькулятор
func (s *SystemCommands) OpenCalculator() error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		// Пробуем разные калькуляторы для Linux
		cmd = exec.Command("gnome-calculator")
		if err := cmd.Start(); err != nil {
			cmd = exec.Command("kcalc")
			if err := cmd.Start(); err != nil {
				cmd = exec.Command("xcalc")
			}
		}
	case "windows":
		cmd = exec.Command("calc.exe")
	case "darwin":
		cmd = exec.Command("open", "-a", "Calculator")
	default:
		return fmt.Errorf("неподдерживаемая платформа: %s", runtime.GOOS)
	}

	fmt.Println("🧮 Открываю калькулятор...")
	return cmd.Start()
}

// OpenNotepad открывает текстовый редактор
func (s *SystemCommands) OpenNotepad() error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		// Пробуем разные редакторы для Linux
		cmd = exec.Command("gedit")
		if err := cmd.Start(); err != nil {
			cmd = exec.Command("kate")
			if err := cmd.Start(); err != nil {
				cmd = exec.Command("nano")
			}
		}
	case "windows":
		cmd = exec.Command("notepad.exe")
	case "darwin":
		cmd = exec.Command("open", "-a", "TextEdit")
	default:
		return fmt.Errorf("неподдерживаемая платформа: %s", runtime.GOOS)
	}

	fmt.Println("📝 Открываю блокнот...")
	return cmd.Start()
}

// OpenFileManager открывает файловый менеджер
func (s *SystemCommands) OpenFileManager() error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", ".")
	case "windows":
		cmd = exec.Command("explorer.exe")
	case "darwin":
		cmd = exec.Command("open", ".")
	default:
		return fmt.Errorf("неподдерживаемая платформа: %s", runtime.GOOS)
	}

	fmt.Println("📁 Открываю файловый менеджер...")
	return cmd.Start()
}

// VolumeUp увеличивает громкость
func (s *SystemCommands) VolumeUp() error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("amixer", "set", "Master", "5%+")
	case "windows":
		// Для Windows требуется дополнительный инструмент
		fmt.Println("🔊 Команда громкости для Windows требует дополнительной настройки")
		return nil
	case "darwin":
		cmd = exec.Command("osascript", "-e", "set volume output volume (output volume of (get volume settings) + 10)")
	default:
		return fmt.Errorf("неподдерживаемая платформа: %s", runtime.GOOS)
	}

	fmt.Println("🔊 Увеличиваю громкость...")
	return cmd.Run()
}

// VolumeDown уменьшает громкость
func (s *SystemCommands) VolumeDown() error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("amixer", "set", "Master", "5%-")
	case "windows":
		fmt.Println("🔉 Команда громкости для Windows требует дополнительной настройки")
		return nil
	case "darwin":
		cmd = exec.Command("osascript", "-e", "set volume output volume (output volume of (get volume settings) - 10)")
	default:
		return fmt.Errorf("неподдерживаемая платформа: %s", runtime.GOOS)
	}

	fmt.Println("🔉 Уменьшаю громкость...")
	return cmd.Run()
}

// Mute выключает/включает звук
func (s *SystemCommands) Mute() error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("amixer", "set", "Master", "toggle")
	case "windows":
		fmt.Println("🔇 Команда отключения звука для Windows требует дополнительной настройки")
		return nil
	case "darwin":
		cmd = exec.Command("osascript", "-e", "set volume output muted true")
	default:
		return fmt.Errorf("неподдерживаемая платформа: %s", runtime.GOOS)
	}

	fmt.Println("🔇 Переключаю звук...")
	return cmd.Run()
}

// translateWeekday переводит день недели на русский
func translateWeekday(day string) string {
	weekdays := map[string]string{
		"Monday":    "Понедельник",
		"Tuesday":   "Вторник",
		"Wednesday": "Среда",
		"Thursday":  "Четверг",
		"Friday":    "Пятница",
		"Saturday":  "Суббота",
		"Sunday":    "Воскресенье",
	}

	if translated, ok := weekdays[day]; ok {
		return translated
	}
	return day
}
