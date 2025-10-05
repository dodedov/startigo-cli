package git

import (
	"fmt"
	"os/exec"
)

// Clone клонирует репозиторий в указанную папку с заданной веткой
func Clone(repo, branch, target string) error {
	fmt.Printf("🔗 Клонирование %s → %s [%s]\n", repo, target, branch)

	cmd := exec.Command("git", "clone", "--branch", branch, "--depth", "1", repo, target)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ошибка git clone: %v\n%s", err, string(output))
	}
	return nil
}
