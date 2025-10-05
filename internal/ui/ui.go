package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/pelletier/go-toml"
)

var messages *toml.Tree

// LoadMessages загружает TOML-файл с текстами
func LoadMessages(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	tree, err := toml.Load(string(data))
	if err != nil {
		return err
	}
	messages = tree
	return nil
}

// renderMessage подставляет переменные в шаблон
func renderMessage(template string, vars map[string]string) string {
	for key, val := range vars {
		template = strings.ReplaceAll(template, "{"+key+"}", val)
	}
	return template
}

// PrintMessage выводит одно сообщение по ключу
func PrintMessage(key string, vars map[string]string) {
	raw := messages.Get(key)
	if raw == nil {
		fmt.Println("⚠️ [ui] Сообщение не найдено:", key)
		return
	}
	text := renderMessage(raw.(string), vars)
	fmt.Println(text)
}

// PrintHelp выводит справку по всем командам
func PrintHelp() {
	PrintMessage("help.header", nil)
	PrintMessage("help.init", nil)
	PrintMessage("help.validate", nil)
	PrintMessage("help.list", nil)
	PrintMessage("help.install", nil)
	PrintMessage("help.install_all", nil)
	PrintMessage("help.help", nil)
}

// PrintListModules выводит список доступных модулей
func PrintListModules(modules []string) {
	PrintMessage("list.header", nil)
	for _, m := range modules {
		PrintMessage("list.item", map[string]string{"name": m})
	}
}
