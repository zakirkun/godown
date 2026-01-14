package utils

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/atotto/clipboard"
)

// GetFolderFromClipboard reads the clipboard content and validates it as a folder path
func GetFolderFromClipboard() (string, error) {
	content, err := clipboard.ReadAll()
	if err != nil {
		return "", err
	}

	// Clean the path
	path := strings.TrimSpace(content)
	path = strings.Trim(path, "\"") // Remove quotes if present

	// Check if it's a valid directory
	if IsValidFolder(path) {
		return filepath.Clean(path), nil
	}

	return "", os.ErrNotExist
}

// IsValidFolder checks if the path exists and is a directory
func IsValidFolder(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// GetDefaultDownloadFolder returns the user's Downloads folder or current directory
func GetDefaultDownloadFolder() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}

	downloads := filepath.Join(home, "Downloads")
	if IsValidFolder(downloads) {
		return downloads
	}

	return home
}
