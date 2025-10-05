package cmd

import (
	"startigo-cli/internal/module"
	"startigo-cli/internal/ui"
)

// InstallModule устанавливает модуль по имени из modules.toml
func InstallModule(name string) {
	mod, err := module.GetModuleByName(name, "modules.toml")
	if err != nil {
		ui.PrintMessage("install.not_found", map[string]string{
			"name": name,
		})
		return
	}

	if mod.IsInstalled() {
		ui.PrintMessage("install.skip", map[string]string{
			"name": name,
		})
		return
	}

	ui.PrintMessage("install.start", map[string]string{
		"name": name,
	})

	if err := mod.Clone(); err != nil {
		ui.PrintMessage("install.error", map[string]string{
			"name": name,
			"err":  err.Error(),
		})
		return
	}

	ui.PrintMessage("install.success", map[string]string{
		"name": name,
	})
}
