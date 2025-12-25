package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"edge-home-control/internal/storage"
)

func EventsHandler(store *storage.EventStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := 50

		if l := r.URL.Query().Get("limit"); l != "" {
			if v, err := strconv.Atoi(l); err == nil {
				limit = v
			}
		}

		events, err := store.List(limit)
		if err != nil {
			http.Error(w, "failed to load events", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(events)
	}
}
