package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUsername string `json:"current_user_name"`
}

func getConfigFilePath() (string, error) {
	homedir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("Couldn't get the json file's path: %w", err)
	}

	return filepath.Join(homedir, configFileName), nil
}

func Read() (Config, error) {
	jsonPath, err := getConfigFilePath()
	if err != nil {
		return Config{}, fmt.Errorf("Couldn't detect the json file path: %w", err)
	}

	jsonFile, err := os.Open(jsonPath)
	if err != nil {
		return Config{}, fmt.Errorf("Couldn't read the json file: %w", err)
	}
	defer jsonFile.Close()

	var cfg Config

	if err := json.NewDecoder(jsonFile).Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("Couldn't decode the json data: %w", err)
	}

	return cfg, nil
}

func (cfg *Config) SetUser(username string) error {
	cfg.CurrentUsername = username
	return write(*cfg)
}

func write(cfg Config) error {
	jsonPath, err := getConfigFilePath()
	if err != nil {
		return fmt.Errorf("Couldn't detect the json file path: %w", err)
	}

	file, err := os.Create(jsonPath)
	if err != nil {
		return fmt.Errorf("Couldn't create the json file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "    ")
	return encoder.Encode(cfg)
}
