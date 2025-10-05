package fs

import (
	"fmt"
	"os"
	"time"
)

// SafeRemove пытается удалить путь с повторными попытками
func SafeRemove(path string) error {
	for i := 0; i < 5; i++ {
		err := os.RemoveAll(path)
		if err == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("не удалось удалить: %v", path)
}

// Exists проверяет, существует ли путь
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// EnsureDir создаёт директорию, если её нет
func EnsureDir(path string) error {
	if Exists(path) {
		return nil
	}
	return os.MkdirAll(path, 0755)
}

// RemoveGit удаляет .git внутри указанной папки
func RemoveGit(target string) error {
	gitPath := target + string(os.PathSeparator) + ".git"
	return SafeRemove(gitPath)
}
