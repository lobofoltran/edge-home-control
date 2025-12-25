package api

import (
	"net/http"

	"edge-home-control/internal/config"
	"edge-home-control/internal/mqtt"
	"edge-home-control/internal/storage"

	"github.com/gorilla/mux"
)

func NewRouter(cfg *config.Config, mqtt *mqtt.Client, store *storage.EventStore) http.Handler {
	r := mux.NewRouter()

	h := &Handler{
		Config: cfg,
		MQTT:   mqtt,
	}

	r.HandleFunc("/api/health", h.Health).Methods("GET")
	r.HandleFunc("/api/mqtt/publish", h.PublishMQTT).Methods("POST")
	r.Handle("/api/events", EventsHandler(store))

	return r
}
