package mqtt

import (
	"log/slog"
	"strings"
	"time"

	"edge-home-control/internal/events"
	"edge-home-control/internal/storage"

	paho "github.com/eclipse/paho.mqtt.golang"
)

type Subscriber struct {
	client *Client
	store  *storage.EventStore
	emit   func(event events.Event)
}

func NewSubscriber(
	client *Client,
	store *storage.EventStore,
	emit func(event events.Event),
) *Subscriber {
	return &Subscriber{
		client: client,
		store:  store,
		emit:   emit,
	}
}

func (s *Subscriber) Start() {
	slog.Info("starting MQTT subscriber", "topic", "home/#")

	token := s.client.client.Subscribe(
		"home/#",
		0,
		func(_ paho.Client, msg paho.Message) {
			event := mapMessageToEvent(msg.Topic(), string(msg.Payload()))

			_ = s.store.Save(event)

			slog.Info(
				"mqtt message received",
				"topic", event.Source,
				"type", event.Type,
				"payload", event.Payload,
			)

			s.emit(event)
		},
	)

	if token.Wait() && token.Error() != nil {
		slog.Error("mqtt subscribe failed", "error", token.Error())
	}
}

func mapMessageToEvent(topic string, payload string) events.Event {
	eventType := "generic"

	switch {
	case strings.Contains(topic, "motion"):
		eventType = "motion_detected"
	case strings.Contains(topic, "button"):
		eventType = "button_pressed"
	}

	return events.Event{
		Type:      eventType,
		Source:    topic,
		Timestamp: time.Now(),
		Payload: map[string]interface{}{
			"value": payload,
		},
	}
}
