package main

import (
	"fmt"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type MQTT struct {
	client mqtt.Client
}

func NewMQTT(cfg *Config) *MQTT {
	opts := mqtt.NewClientOptions().
		AddBroker(cfg.MQTT.Broker).
		SetClientID(
			fmt.Sprintf(
				"motion-watcher-%s-%d",
				cfg.CameraID,
				time.Now().UnixNano(),
			),
		)

	if cfg.MQTT.Username != "" {
		opts.SetUsername(cfg.MQTT.Username)
		opts.SetPassword(cfg.MQTT.Password)
	}

	client := mqtt.NewClient(opts)

	if token := client.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	return &MQTT{client: client}
}

func (m *MQTT) Publish(cameraID, snapshot string) {
	topic := fmt.Sprintf("home/motion/camera/%s", cameraID)
	payload := fmt.Sprintf(
		`{"detected":true,"snapshot":"%s"}`,
		snapshot,
	)

	m.client.Publish(topic, 0, false, payload)
}
