# Architecture — Edge Home Control

This project implements a **local-first, event-driven edge architecture** designed to run on a Raspberry Pi or similar low-power devices.

The system prioritizes:
- Local processing
- Deterministic behavior
- Minimal external dependencies
- Security by design

No cloud services are required.

---

## High-Level Overview

```
Cameras
│
▼
ffmpeg (snapshots)
│
▼
Motion Watcher (Go, systemd)
│
▼
MQTT (Mosquitto)
│
▼
Backend API (Go)
│
├── SQLite (events)
├── Automations Engine
├── Pi-hole Control
│
▼
NGINX → Frontend (React)
```


---

## Core Components

### Motion Watcher
- Runs as a **systemd service**
- Watches snapshot directories
- Applies cooldown/debounce
- Publishes motion events via MQTT

### MQTT Broker
- Mosquitto with authentication and ACLs
- Central event bus
- Loose coupling between producers and consumers

### Backend
- Go-based HTTP API
- Persists events in SQLite
- Applies automation rules
- Integrates with Pi-hole

### Frontend
- Static React application
- Served via NGINX
- Displays event timeline and system state

### Networking
- WireGuard VPN for secure remote access
- No ports exposed publicly

---

## Design Principles

- Event-driven over polling
- Edge-first processing
- Stateless services where possible
- Explicit infrastructure
- No SSH-based management

---

## Non-Goals

- Cloud integration
- AI/ML inference (future possibility)
- Large-scale multi-node orchestration
