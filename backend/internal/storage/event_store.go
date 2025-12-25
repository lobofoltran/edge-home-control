package storage

import (
	"database/sql"
	"encoding/json"

	"edge-home-control/internal/events"

	_ "modernc.org/sqlite"
)

type EventStore struct {
	db *sql.DB
}

func NewEventStore(path string) (*EventStore, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	store := &EventStore{db: db}
	if err := store.migrate(); err != nil {
		return nil, err
	}

	return store, nil
}

func (s *EventStore) migrate() error {
	query := `
	CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		type TEXT NOT NULL,
		source TEXT NOT NULL,
		timestamp DATETIME NOT NULL,
		payload TEXT
	);
	`
	_, err := s.db.Exec(query)
	return err
}

func (s *EventStore) Save(event events.Event) error {
	payload, _ := json.Marshal(event.Payload)

	_, err := s.db.Exec(
		`INSERT INTO events (type, source, timestamp, payload)
		 VALUES (?, ?, ?, ?)`,
		event.Type,
		event.Source,
		event.Timestamp.UTC(),
		string(payload),
	)

	return err
}

func (s *EventStore) List(limit int) ([]events.Event, error) {
	rows, err := s.db.Query(
		`SELECT type, source, timestamp, payload
		 FROM events
		 ORDER BY timestamp DESC
		 LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []events.Event

	for rows.Next() {
		var (
			e       events.Event
			payload string
		)

		if err := rows.Scan(
			&e.Type,
			&e.Source,
			&e.Timestamp,
			&payload,
		); err != nil {
			return nil, err
		}

		_ = json.Unmarshal([]byte(payload), &e.Payload)
		result = append(result, e)
	}

	return result, nil
}
