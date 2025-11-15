package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

func Read() (Config, error) {
	configFilePath, err := getConfigFilePath()

	if err != nil {
		return Config{}, err
	}

	data, err := os.ReadFile(configFilePath)

	if err != nil {
		return Config{}, err
	}

	var config Config
	err = json.Unmarshal(data, &config)

	if err != nil {
		return Config{}, err
	}

	return config, nil
}

func (c *Config) SetUser(username string) error {
	c.CurrentUserName = username

	return write(*c)
}

func getConfigFilePath() (string, error) {
	homePath, err := os.UserHomeDir()

	if err != nil {
		return "", err
	}

	fullPath := filepath.Join(homePath, configFileName)
	return fullPath, nil
}

func write(cfg Config) error {
	configFilePath, err := getConfigFilePath()

	if err != nil {
		return err
	}

	data, err := json.Marshal(cfg)

	if err != nil {
		return err
	}

	err = os.WriteFile(configFilePath, data, 0666)

	if err != nil {
		return err
	}

	return nil
}
