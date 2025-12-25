package api

import (
	"encoding/json"
	"net/http"

	"edge-home-control/internal/config"
	"edge-home-control/internal/mqtt"
)

type Handler struct {
	Config *config.Config
	MQTT   *mqtt.Client
}

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

type MQTTPublishRequest struct {
	Topic   string `json:"topic"`
	Payload string `json:"payload"`
}

func (h *Handler) PublishMQTT(w http.ResponseWriter, r *http.Request) {
	var req MQTTPublishRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.MQTT.Publish(req.Topic, req.Payload)
	w.WriteHeader(http.StatusAccepted)
}
