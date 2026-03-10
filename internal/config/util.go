package config

import (
	"encoding/json"
	"os"
	"path"
)

func configPath() (p string, err error) {
	home, err := os.UserHomeDir()

	if err != nil {
		return p, err
	}

	return path.Join(home, ".gatorconfig.json"), nil
}

func Read() (c Config) {
	confPath, err := configPath()

	if err != nil {
		return c
	}

	data, err := os.ReadFile(confPath)

	if err != nil {
		return c
	}

	_ = json.Unmarshal(data, &c)

	return c
}
