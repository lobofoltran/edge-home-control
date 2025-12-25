package automations

import (
	"log"
	"strings"
	"sync"
	"time"

	"edge-home-control/internal/events"
	"edge-home-control/internal/mqtt"
	"edge-home-control/internal/pihole"
)

//
// ─────────────────────────────────────────────
// Core types
// ─────────────────────────────────────────────
//

// Condition represents a boolean predicate over an event
type Condition func(event events.Event) bool

// Action represents a side effect triggered by a rule
type Action func(event events.Event)

// Rule defines a simple automation rule
type Rule struct {
	Name       string
	Conditions []Condition
	Actions    []Action
}

// Engine is the automation runtime
type Engine struct {
	rules        []Rule
	mqtt         *mqtt.Client
	pihole       *pihole.Client
	mu           sync.RWMutex
	eventChannel chan events.Event
}

//
// ─────────────────────────────────────────────
// Engine lifecycle
// ─────────────────────────────────────────────
//

// NewEngine creates a new automation engine
func NewEngine(
	mqttClient *mqtt.Client,
	piholeClient *pihole.Client,
) *Engine {
	return &Engine{
		rules:        []Rule{},
		mqtt:         mqttClient,
		pihole:       piholeClient,
		eventChannel: make(chan events.Event, 100),
	}
}

// Start begins event processing loop
func (e *Engine) Start() {
	go func() {
		for event := range e.eventChannel {
			e.process(event)
		}
	}()
}

// Emit sends an event to the engine
func (e *Engine) Emit(event events.Event) {
	e.eventChannel <- event
}

//
// ─────────────────────────────────────────────
// Rule management
// ─────────────────────────────────────────────
//

// RegisterRule adds a new rule to the engine
func (e *Engine) RegisterRule(rule Rule) {
	e.mu.Lock()
	defer e.mu.Unlock()

	log.Println("[automations] registered rule:", rule.Name)
	e.rules = append(e.rules, rule)
}

//
// ─────────────────────────────────────────────
// Event processing
// ─────────────────────────────────────────────
//

func (e *Engine) process(event events.Event) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	for _, rule := range e.rules {
		if e.evaluate(rule, event) {
			log.Println("[automations] rule matched:", rule.Name)
			for _, action := range rule.Actions {
				action(event)
			}
		}
	}
}

func (e *Engine) evaluate(rule Rule, event events.Event) bool {
	for _, cond := range rule.Conditions {
		if !cond(event) {
			return false
		}
	}
	return true
}

//
// ─────────────────────────────────────────────
// Built-in Conditions
// ─────────────────────────────────────────────
//

// EventType matches event.Type
func EventType(t string) Condition {
	return func(event events.Event) bool {
		return event.Type == t
	}
}

// SourceContains checks event.Source
func SourceContains(value string) Condition {
	return func(event events.Event) bool {
		return strings.Contains(event.Source, value)
	}
}

// AfterHour checks current time
func AfterHour(hour int) Condition {
	return func(_ events.Event) bool {
		return time.Now().Hour() >= hour
	}
}

//
// ─────────────────────────────────────────────
// Built-in Actions
// ─────────────────────────────────────────────
//

// PublishMQTT publishes a message
func (e *Engine) PublishMQTT(topic string, payload string) Action {
	return func(_ events.Event) {
		log.Println("[automations] publishing MQTT:", topic)
		e.mqtt.Publish(topic, payload)
	}
}

// DisableDNS disables Pi-hole temporarily
func (e *Engine) DisableDNS(seconds int) Action {
	return func(_ events.Event) {
		log.Println("[automations] disabling DNS for", seconds, "seconds")
		err := e.pihole.Disable(seconds)
		if err != nil {
			log.Println("[automations] pihole error:", err)
		}
	}
}

//
// ─────────────────────────────────────────────
// Example rules (can be moved to config later)
// ─────────────────────────────────────────────
//

// LoadDefaultRules registers base rules
func (e *Engine) LoadDefaultRules() {
	e.RegisterRule(Rule{
		Name: "Turn light on when motion detected at night",
		Conditions: []Condition{
			EventType("motion_detected"),
			SourceContains("camera"),
			AfterHour(18),
		},
		Actions: []Action{
			e.PublishMQTT("home/living-room/light/set", "on"),
		},
	})

	e.RegisterRule(Rule{
		Name: "Disable DNS during maintenance button press",
		Conditions: []Condition{
			EventType("button_pressed"),
			SourceContains("maintenance"),
		},
		Actions: []Action{
			e.DisableDNS(300),
		},
	})
}
