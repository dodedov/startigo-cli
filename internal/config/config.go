package config

import (
	"os"

	"github.com/pelletier/go-toml"
)

var cfg *toml.Tree

func init() {
	_ = Load("config.toml")
}

func Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	tree, err := toml.Load(string(data))
	if err != nil {
		return err
	}
	cfg = tree
	return nil
}

func Get(key string) string {
	if cfg == nil {
		return ""
	}
	val := cfg.Get(key)
	if val == nil {
		return ""
	}
	return val.(string)
}
