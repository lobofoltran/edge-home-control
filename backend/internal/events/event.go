package events

import "time"

type Event struct {
	Type      string
	Source    string
	Timestamp time.Time
	Payload   map[string]interface{}
}
