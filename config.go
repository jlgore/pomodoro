package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	WorkDuration  int `json:"work_duration"`  // in minutes
	BreakDuration int `json:"break_duration"` // in minutes
	LongBreakDuration int `json:"long_break_duration"` // in minutes
	SessionsUntilLongBreak int `json:"sessions_until_long_break"`
	WorkMessage string `json:"work_message"`
	BreakMessage string `json:"break_message"`
}

func DefaultConfig() Config {
	return Config{
		WorkDuration:  25,
		BreakDuration: 5,
		LongBreakDuration: 15,
		SessionsUntilLongBreak: 4,
		WorkMessage: "Focus time! Let's get things done.",
		BreakMessage: "Time to relax and recharge!",
	}
}

func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	configDir := filepath.Join(homeDir, ".config", "pomodoro")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(configDir, "config.json"), nil
}

func LoadConfig() (Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return DefaultConfig(), err
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		// If file doesn't exist, create it with defaults
		if os.IsNotExist(err) {
			config := DefaultConfig()
			_ = SaveConfig(config)
			return config, nil
		}
		return DefaultConfig(), err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return DefaultConfig(), err
	}

	return config, nil
}

func SaveConfig(config Config) error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}
