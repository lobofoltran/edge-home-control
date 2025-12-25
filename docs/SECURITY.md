# Security Model

This document outlines the security posture of the system.

---

## Network Security

- No public exposure
- All access via WireGuard VPN
- Local network trust boundary

---

## Authentication

- MQTT requires username/password
- ACLs restrict topic access
- No anonymous access

---

## Secrets Management

- Secrets never committed to git
- `.env` and `config.json` ignored
- Example files provided

---

## Process Isolation

- Services run as non-root
- systemd user services for watchers
- Containers isolated via Docker

---

## Attack Surface

- No SSH exposed
- No cloud endpoints
- No public APIs

---

## Future Improvements

- TLS for MQTT
- mTLS for backend API
- Encrypted SQLite
