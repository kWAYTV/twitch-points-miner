package main

import (
	"bytes"
	"os"
	"strings"
	"time"

	"github.com/kWAYTV/twitch-points-miner/internal/events"
	"github.com/kWAYTV/twitch-points-miner/internal/logging"
)

// configPollInterval is how often config.json is looked at for a change. The
// file is read rather than watched through the system: that works the same on
// every platform and through a Docker bind mount.
const configPollInterval = 2 * time.Second

// configWatch notices config.json changing while the miner runs.
type configWatch struct {
	path string
	// seen is the file as it was at the last look. A change is acted on once
	// two looks in a row agree, so a file caught half written is not loaded.
	seen []byte
	// running is the file the settings in use were loaded from.
	running []byte
	// handled is the last content that was acted on, loaded or refused, so
	// that a refused file is reported once and not at every look.
	handled []byte
}

// newConfigWatch starts from the file as it is now, which has to be the one
// the settings in use were loaded from.
func newConfigWatch(path string) *configWatch {
	raw, _ := os.ReadFile(path)
	return &configWatch{path: path, seen: raw, running: raw, handled: raw}
}

// next waits until the file has changed into settings that load, and returns
// them. It looks once per interval.
func (w *configWatch) next(logger *logging.Logger, interval time.Duration) config {
	for {
		time.Sleep(interval)
		if cfg, ok := w.check(logger); ok {
			return cfg
		}
	}
}

// check looks at the file once. It returns the new settings when the file
// has changed, has stopped changing and loads. A file that does not load is
// reported and the settings in use are kept. A change of layout alone, such
// as indentation or the order of the keys, is not a change.
func (w *configWatch) check(logger *logging.Logger) (config, bool) {
	raw, err := os.ReadFile(w.path)
	if err != nil {
		// Missing for a moment while an editor replaces it: look again later.
		return config{}, false
	}
	settled := bytes.Equal(raw, w.seen)
	w.seen = raw
	if !settled || bytes.Equal(raw, w.handled) {
		return config{}, false
	}
	w.handled = raw
	changed, comparable := changedSettings(w.running, raw)
	if comparable && len(changed) == 0 {
		return config{}, false
	}
	cfg, err := loadOrCreateConfig(w.path)
	if err != nil {
		logger.ErrorEventf(events.EventConfigReload, "Config change ignored, the miner keeps its settings: %v", err)
		return config{}, false
	}
	// Loading may have rewritten the file, which is not another change.
	if rewritten, err := os.ReadFile(w.path); err == nil {
		raw = rewritten
	}
	w.seen, w.running, w.handled = raw, raw, raw
	logger.EmojiEventf(":arrows_counterclockwise:", events.EventConfigReload, "Config changed (%s): restarting the session with the new settings", strings.Join(changed, ", "))
	return cfg, true
}
