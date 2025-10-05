package main

import (
	"os"

	"startigo-cli/cmd"
	"startigo-cli/internal/config"
	"startigo-cli/internal/ui"
)

func main() {
	// Загружаем config.toml
	if err := config.Load("config.toml"); err != nil {
		ui.PrintMessage("config.load_error", map[string]string{
			"err": err.Error(),
		})
	}

	// Загружаем messages.toml
	if err := ui.LoadMessages("messages.toml"); err != nil {
		panic("❌ Не удалось загрузить messages.toml: " + err.Error())
	}

	if len(os.Args) < 2 {
		ui.PrintHelp()
		return
	}

	switch os.Args[1] {
	case "init":
		cmd.InitProject(os.Args[2:])
	case "install":
		if len(os.Args) < 3 {
			ui.PrintMessage("install.not_found", map[string]string{
				"name": "",
			})
			return
		}
		cmd.InstallModule(os.Args[2])
	case "install-all":
		cmd.InstallAll()
	case "list-modules":
		cmd.ListModules()
	case "help":
		ui.PrintHelp()
	default:
		ui.PrintHelp()
	}
}
