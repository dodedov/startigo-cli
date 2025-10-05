package cmd

import (
	"os"
	"os/exec"
	"path/filepath"

	"startigo-cli/internal/config"
	"startigo-cli/internal/fs"
	"startigo-cli/internal/ui"
)

func InitProject(args []string) {
	if len(args) < 1 {
		ui.PrintMessage("init.missing_name", nil)
		return
	}

	projectName := args[0]

	repoURL := config.Get("init.repo_url")
	branch := config.Get("init.branch")

	ui.PrintMessage("init.start", map[string]string{
		"name":   projectName,
		"branch": branch,
	})

	// Проверка, существует ли папка
	if _, err := os.Stat(projectName); err == nil {
		ui.PrintMessage("init.folder_exists", map[string]string{
			"name": projectName,
		})
		return
	}

	// Клонирование репозитория
	cmd := exec.Command("git", "clone", "--branch", branch, repoURL, projectName)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		ui.PrintMessage("init.clone_error", map[string]string{
			"err": err.Error(),
		})
		return
	}

	// Удаление .git
	gitDir := filepath.Join(projectName, ".git")
	if err := fs.SafeRemove(gitDir); err != nil {
		ui.PrintMessage("init.git_cleanup_failed", map[string]string{
			"err": err.Error(),
		})
	} else {
		ui.PrintMessage("init.git_cleanup_success", nil)
	}

	ui.PrintMessage("init.success", map[string]string{
		"name": projectName,
	})
}
