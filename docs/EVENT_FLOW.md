# Event Flow

This document describes how motion detection events flow through the system.

---

## Motion Detection Flow

1. Camera captures stream
2. ffmpeg extracts snapshots on motion
3. Snapshot file is written to disk
4. Motion Watcher detects file creation
5. Cooldown is applied
6. Event is published to MQTT

```json
{
  "camera_id": "front-door",
  "snapshot": "frame_001.jpg",
  "detected": true,
  "timestamp": "2025-12-25T19:30:00Z"
}
```

---

## Backend Processing

7. Backend subscribes to MQTT topics
8. Event is validated
9. Event is persisted in SQLite
10. Automation rules are evaluated

---

## Automation Actions (Examples)

11. Enable / disable Pi-hole blocking
12. Trigger notifications
13. Future: control smart plugs, lights