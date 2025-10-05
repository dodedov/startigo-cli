package module

import (
	"errors"
	"os"

	"startigo-cli/internal/config"
	"startigo-cli/internal/fs"
	"startigo-cli/internal/git"

	"github.com/pelletier/go-toml"
)

// Структура одного модуля
type Module struct {
	Name   string `toml:"name"`
	Repo   string `toml:"repo"` // может быть пустым — будет подставлен из config.toml
	Branch string `toml:"branch"`
	Target string `toml:"target"`
}

// LoadAllModules загружает все модули из TOML-файла и подставляет Repo из config.toml
func LoadAllModules(path string) ([]Module, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw struct {
		Modules []Module `toml:"module"`
	}
	if err := toml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	for i, m := range raw.Modules {
		if m.Repo == "" {
			raw.Modules[i].Repo = config.Get("module_urls." + m.Name)
		}
	}

	return raw.Modules, nil
}

// GetModuleByName ищет модуль по имени
func GetModuleByName(name string, path string) (Module, error) {
	modules, err := LoadAllModules(path)
	if err != nil {
		return Module{}, err
	}
	for _, m := range modules {
		if m.Name == name {
			return m, nil
		}
	}
	return Module{}, errors.New("модуль не найден: " + name)
}

// IsInstalled проверяет, существует ли целевая папка модуля
func (m Module) IsInstalled() bool {
	return fs.Exists(m.Target)
}

// Clone клонирует репозиторий модуля
func (m Module) Clone() error {
	return git.Clone(m.Repo, m.Branch, m.Target)
}
