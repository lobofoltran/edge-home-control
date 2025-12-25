# Architectural Trade-offs

This project intentionally makes specific trade-offs to favor clarity, robustness, and learning.

---

## SQLite vs PostgreSQL

**Chosen:** SQLite  
**Why:**
- Local-first
- Zero setup
- Sufficient for edge workloads

---

## MQTT vs HTTP

**Chosen:** MQTT  
**Why:**
- Asynchronous
- Decoupled producers/consumers
- Low overhead

---

## systemd vs Docker for Watchers

**Chosen:** systemd  
**Why:**
- Native OS supervision
- Lower overhead
- Better filesystem access

---

## No Cloud Services

**Chosen intentionally**
- Privacy
- Offline capability
- Deterministic latency

---

## ffmpeg-based Detection

**Trade-off:**
- CPU-bound
- Simple and predictable
- No ML dependencies

---

## Summary

The system favors:
- Simplicity over scale
- Determinism over abstraction
- Control over convenience