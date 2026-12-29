package main

import (
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// appWindow is the main window, set in main.go; used by CloseNow.
var appWindow *application.WebviewWindow

// FileService exposes open/save dialogs and file IO to the frontend.
type FileService struct{}

// CloseNow force-closes the window after the user confirmed closing.
func (f *FileService) CloseNow() {
	if appWindow != nil {
		appWindow.Close()
	}
}

// StartupFile returns the file passed as a command-line argument (markpad file.md).
func (f *FileService) StartupFile() (string, string, error) {
	if len(os.Args) < 2 {
		return "", "", nil
	}
	p := os.Args[1]
	if !filepath.IsAbs(p) {
		p, _ = filepath.Abs(p)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return "", "", err
	}
	return p, string(data), nil
}

// Open shows an open-file dialog and returns the picked file's path and content.
func (f *FileService) Open() (path string, content string, err error) {
	dialog := application.Get().Dialog.OpenFile()
	dialog.CanChooseFiles(true)
	dialog.CanChooseDirectories(false)
	dialog.CanCreateDirectories(true)
	dialog.AddFilter("Markdown", "*.md;*.markdown;*.txt")
	path, err = dialog.PromptForSingleSelection()
	if err != nil || path == "" {
		return "", "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return path, "", err
	}
	return path, string(data), nil
}

// SaveAs shows a save-file dialog, then writes content and returns the chosen path.
func (f *FileService) SaveAs(content string) (string, error) {
	dialog := application.Get().Dialog.SaveFile()
	dialog.CanCreateDirectories(true)
	dialog.AddFilter("Markdown", "*.md")
	dialog.SetFilename("未命名.md")
	path, err := dialog.PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return path, err
	}
	return path, nil
}

// Save writes content to path.
func (f *FileService) Save(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}
