package mqtt

import (
	"log"

	"edge-home-control/internal/config"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type Client struct {
	client mqtt.Client
	cfg    *config.Config
}

func New(cfg *config.Config) *Client {
	return &Client{cfg: cfg}
}

func (c *Client) Connect() {
	opts := mqtt.NewClientOptions().
		AddBroker(c.cfg.MqttBroker).
		SetUsername(c.cfg.MqttUser).
		SetPassword("1234")

	c.client = mqtt.NewClient(opts)

	if token := c.client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal("MQTT connection failed:", token.Error())
	}

	log.Println("MQTT connected")
}

func (c *Client) Publish(topic, payload string) {
	token := c.client.Publish(topic, 0, false, payload)
	token.Wait()
}
