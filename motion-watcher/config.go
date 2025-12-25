package main

import (
	"encoding/json"
	"os"
)

type Config struct {
	CameraID        string     `json:"camera_id"`
	WatchDir        string     `json:"watch_dir"`
	CooldownSeconds int        `json:"cooldown_seconds"`
	MQTT            MQTTConfig `json:"mqtt"`
}

type MQTTConfig struct {
	Broker   string `json:"broker"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
