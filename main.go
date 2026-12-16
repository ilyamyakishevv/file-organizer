package main

import "fmt"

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

func main() {
	for format, folder := range DefaultRules {
		fmt.Printf("Расширение: %s-> Папка: %s\n", format, folder)
	}
}
