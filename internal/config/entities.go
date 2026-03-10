package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	DBUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func (c *Config) SetUser(n string) error {
	c.CurrentUserName = n

	confPath, err := configPath()

	if err != nil {
		return err
	}

	data, err := json.Marshal(c)

	if err != nil {
		return err
	}

	return os.WriteFile(confPath, data, 0664)
}
