# Edge Home Control Platform

A **local-first edge platform** running on a **Raspberry Pi** that integrates **network control (Pi-hole)**, **IoT automation via MQTT**, a **custom web UI**, and **secure remote access**, designed to operate reliably even under **hardware and network constraints**.

This project was built as a **portfolio-grade system**, focusing on **real-world edge engineering**, not cloud abstractions or demos.

---

## Purpose

The goal of this project is to build a **home edge control plane** that:

- Governs DNS filtering and network policies
- Controls and automates IoT devices
- Exposes a unified web dashboard
- Operates **offline-first**
- Can be accessed securely from anywhere via VPN

The Raspberry Pi is treated as a **real production node**, not a toy device.

---

## What This Project Demonstrates

- Edge computing under resource constraints
- Linux and systemd in real operation
- DNS-level network control
- Event-driven architecture using MQTT
- Backend–frontend integration
- Secure networking (VPN, no public exposure)
- Platform thinking applied to a home environment

This project intentionally complements cloud-native systems by focusing on **low-level control and reliability at the edge**.

---

## High-Level Architecture

```
             ┌────────────────────┐
             │   React Frontend   │
             │ (Local Web UI)     │
             └─────────▲──────────┘
                       │ HTTP
               ┌───────┴─────────┐
               │  Backend API    │
               │  (Go)           │
               └───────▲─────────┘
                       │
    ┌──────────────────┼──────────────────┐
    │                  │                  │
┌───┴───────────┐ ┌────┴───────────┐ ┌────┴───────────┐
│ Pi-hole       │ │ MQTT Broker    │ │ Automation     │
│ DNS Filtering │ │ (Mosquitto)    │ │ Engine         │
└───────────────┘ └────────────────┘ └────────────────┘
                ▲
                │
          WireGuard VPN
                │
         Secure Remote Access
```


---

## Core Components

### Raspberry Pi (Edge Node)

- Raspberry Pi OS / Ubuntu Server
- Runs 24/7
- systemd-managed services
- No manual intervention after setup

The Raspberry Pi is treated as a **persistent infrastructure node**.

---

### Pi-hole (DNS Control Plane)

Pi-hole is used not just as an ad blocker, but as a **network policy engine**.

**Capabilities:**
- DNS filtering per device
- Time-based blocking profiles (e.g. work / leisure)
- Centralized DNS visibility
- Policy control via backend API

The backend governs Pi-hole rules instead of manual UI usage.

---

### Backend API (Go)

The backend acts as the **local control plane**.

**Responsibilities:**
- REST API for the frontend
- Pi-hole API integration
- MQTT event orchestration
- Automation rule execution
- Local state management
- Future support for camera events and snapshots

**Why Go:**
- Single static binary
- Low memory footprint
- Fast startup
- Excellent fit for edge environments

---

### MQTT (Event Backbone)

MQTT is used as the **local event bus**.

**Use cases:**
- IoT device state updates
- Sensor events
- Button triggers
- Automation inputs

**Broker:**
- Mosquitto (local)

**Example topics:**

```
home/living-room/light/set
home/living-room/light/status
home/motion/camera1
```


MQTT enables **low-latency, offline-capable automation**.

---

### Automation Engine

A lightweight **rule-based engine** that runs locally.

**Example rule:**

```
IF motion_detected AND time > 18:00
THEN turn_on_light
```


- Declarative rules
- Deterministic execution
- No cloud dependency
- Event-driven

---

### Frontend (React + TypeScript)

A **local-first web dashboard**, not a cloud app.

**Features:**
- Network status overview
- Pi-hole DNS metrics
- Device and automation control
- Event history
- Camera snapshots (optional phase)

**Deployment:**
- Static build
- Served locally (via backend or Nginx)

---

### Secure Remote Access (VPN)

Remote access is implemented **correctly**, without exposing services publicly.

- WireGuard VPN
- Per-device keys
- Access behaves as if on local LAN

No port forwarding. No public endpoints.

---

## Repository Structure

```
edge-home-control/
├── backend/
│ ├── cmd/
│ ├── internal/
│ │ ├── api/
│ │ ├── pihole/
│ │ ├── mqtt/
│ │ ├── automations/
│ │ └── events/
│ └── systemd/
│ └── edge-backend.service
│
├── frontend/
│ ├── src/
│ └── dist/
│
├── infra/
│ ├── pihole/
│ ├── mqtt/
│ └── wireguard/
│
├── scripts/
│ ├── install.sh
│ └── setup.sh
│
├── docs/
│ ├── architecture.md
│ ├── automations.md
│ ├── networking.md
│ └── tradeoffs.md
│
└── README.md
```


---

## Security Model

- All services are local-only
- No public exposure
- VPN required for remote access
- No cloud relay or third-party dependency
- Principle of least privilege

---

## Roadmap

### Phase 1 — Foundation
- Pi-hole integration
- Backend API
- Frontend dashboard

### Phase 2 — Events
- MQTT broker
- Device simulation
- Event ingestion

### Phase 3 — Automations
- Rule engine
- Local execution

### Phase 4 — Security
- WireGuard VPN
- Remote access

### Phase 5 — Cameras (Optional)
- Motion-triggered snapshots
- Event-based capture
- UI visualization

---

## What This Project Is Not

- A cloud-managed smart home
- A vendor-locked IoT system
- A demo or tutorial project
- A full NVR or AI surveillance system

---

## Final Notes

This project reflects **platform engineering principles applied at the edge**, emphasizing:

- Control over convenience
- Determinism over abstraction
- Local autonomy over cloud dependence

It exists to demonstrate **how complex systems should be designed when resources, connectivity, and reliability truly matter**.
