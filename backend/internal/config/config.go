package config

import "os"

type Config struct {
	HttpAddr   string
	PiholeURL  string
	PiholeKey  string
	MqttBroker string
	MqttUser   string
	MqttPass   string
}

func Load() *Config {
	return &Config{
		HttpAddr:   ":8080",
		PiholeURL:  os.Getenv("PIHOLE_URL"),
		PiholeKey:  os.Getenv("PIHOLE_API_KEY"),
		MqttBroker: os.Getenv("MQTT_BROKER"),
		MqttUser:   os.Getenv("MQTT_USER"),
		MqttPass:   os.Getenv("MQTT_PASS"),
	}
}
