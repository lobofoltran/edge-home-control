package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

func main() {
	cfg, err := LoadConfig("config.json")
	if err != nil {
		log.Fatal("failed to load config:", err)
	}

	if err := os.MkdirAll(cfg.WatchDir, 0755); err != nil {
		log.Fatal(err)
	}

	mqtt := NewMQTT(cfg)

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	if err := watcher.Add(cfg.WatchDir); err != nil {
		log.Fatal(err)
	}

	log.Printf(
		"watching %s (camera=%s, cooldown=%ds)\n",
		cfg.WatchDir,
		cfg.CameraID,
		cfg.CooldownSeconds,
	)

	var lastEventAt time.Time
	cooldown := time.Duration(cfg.CooldownSeconds) * time.Second

	for {
		select {
		case event := <-watcher.Events:
			if event.Op&fsnotify.Create == fsnotify.Create {
				if isSnapshot(event.Name) {
					now := time.Now()

					if now.Sub(lastEventAt) < cooldown {
						continue // debounce
					}

					lastEventAt = now
					snapshot := filepath.Base(event.Name)

					log.Printf("motion detected: %s\n", snapshot)
					mqtt.Publish(cfg.CameraID, snapshot)
				}
			}

		case err := <-watcher.Errors:
			log.Println("watcher error:", err)
		}
	}
}

func isSnapshot(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".jpg" || ext == ".png"
}
