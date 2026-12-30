package main

import (
	"fmt"
	"log"
	"maps"
	"os"
)

var DefaultRules = map[string]string{
	".jpg":  "Images",
	".jpeg": "Images",
	".png":  "Images",
	".txt":  "Documents",
	".docx": "Documents",
	".doc":  "Documents",
	".pdf":  "Documents",
	".mp3":  "Music",
	".wav":  "Music",
	".avi":  "Video",
	".mp4":  "Video",
	".zip":  "Archives",
	".rar":  "Archives",
}

type FileOrganizer struct {
	sourceDir      string
	rulesMap       map[string]string
	processedFiles int
	logFile        *os.File
}

func NewFileOrganizer(sourceDir string) (*FileOrganizer, error) {
	if sourceDir == "" {
		return nil, fmt.Errorf("путь к исходной директории не указан")
	}

	info, err := os.Stat(sourceDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("директория %q не существует: %w", sourceDir, err)
		}
		return nil, fmt.Errorf("не удалось проверить путь %q: %w", sourceDir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("путь %q не является директорией", sourceDir)
	}

	return &FileOrganizer{
		sourceDir: sourceDir,
		rulesMap:  maps.Clone(DefaultRules),
	}, nil
}

func (fo *FileOrganizer) initLog() error {
	log_file, err := os.OpenFile("organizer.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("ошибка при открытии файла: %w", err)
	}
	log.SetOutput(log_file)
	log.SetFlags(log.LstdFlags)
	fo.logFile = log_file
	return nil

}

func (fo *FileOrganizer) logSuccess(message string) {
	log.Printf("[SUCCESS] %s", message)
}

func (fo *FileOrganizer) logError(message string) {
	log.Printf("[ERROR] %s", message)
}

func (fo *FileOrganizer) Close() error {
	if fo.logFile == nil {
		return nil
	}
	err := fo.logFile.Close()
	if err != nil {
		return fmt.Errorf("ошибка при закрытии файла: %w", err)
	}
	return nil
}

func main() {
	sourceDir := "."
	if len(os.Args) > 1 {
		sourceDir = os.Args[1]
	}

	organizer, err := NewFileOrganizer(sourceDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	logError := organizer.initLog()
	if logError != nil {
		fmt.Errorf("ошибка при иннициалиации логгера: %w", logError)
		os.Exit(1)
	}
	defer organizer.Close()
	organizer.logSuccess("Логгер успешно иннициализирован!")

	for format, folder := range organizer.rulesMap {
		fmt.Printf("Расширение: %s -> Папка: %s\n", format, folder)
	}
}
