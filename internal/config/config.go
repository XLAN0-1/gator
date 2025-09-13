package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return homeDir + "/.gatorconfig.json", nil
}

func Read() (Config, error) {
	fullPath, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return Config{}, err
	}
	var config Config

	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, err
	}

	return config, nil

}

func SetUser(config Config) error {
	data, err := json.Marshal(config)
	if err != nil {
		return err
	}

	fullPath, err := getConfigFilePath()
	if err != nil {
		return err
	}
	if err := os.WriteFile(fullPath, data, 0666); err != nil {
		return err
	}

	return nil
}
