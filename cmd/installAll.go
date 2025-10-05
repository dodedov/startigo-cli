package cmd

import (
	"startigo-cli/internal/module"
	"startigo-cli/internal/ui"
)

// InstallAll устанавливает все модули из modules.toml
func InstallAll() {
	modules, err := module.LoadAllModules("modules.toml")
	if err != nil {
		ui.PrintMessage("install.error", map[string]string{
			"name": "все",
			"err":  err.Error(),
		})
		return
	}

	for _, mod := range modules {
		if mod.IsInstalled() {
			ui.PrintMessage("install.skip", map[string]string{
				"name": mod.Name,
			})
			continue
		}

		ui.PrintMessage("install.start", map[string]string{
			"name": mod.Name,
		})

		if err := mod.Clone(); err != nil {
			ui.PrintMessage("install.error", map[string]string{
				"name": mod.Name,
				"err":  err.Error(),
			})
			continue
		}

		ui.PrintMessage("install.success", map[string]string{
			"name": mod.Name,
		})
	}
}
