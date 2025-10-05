package cmd

import (
	"startigo-cli/internal/module"
	"startigo-cli/internal/ui"
)

// ListModules выводит список доступных модулей из modules.toml
func ListModules() {
	modules, err := module.LoadAllModules("modules.toml")
	if err != nil {
		ui.PrintMessage("list.load_error", map[string]string{
			"err": err.Error(),
		})
		return
	}

	var names []string
	for _, m := range modules {
		names = append(names, m.Name)
	}

	ui.PrintListModules(names)
}
