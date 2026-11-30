package main

import (
	"bytes"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/kWAYTV/twitch-points-miner/internal/logging"
)

var watchLogTime = regexp.MustCompile(`(?m)^(\[\w+\]) \d{2}:\d{2} \d{2}/\d{2}/\d{2}: `)

// watchedConfig is a config file as the miner writes it, being watched, with
// what the watch logs. change rewrites the file with some settings replaced.
type watchedConfig struct {
	t      *testing.T
	path   string
	watch  *configWatch
	logger *logging.Logger
	log    *bytes.Buffer
}

func watchConfig(t *testing.T) *watchedConfig {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	writeFile(t, path, formatted(t, defaultConfig()))
	log := &bytes.Buffer{}
	return &watchedConfig{
		t:      t,
		path:   path,
		watch:  newConfigWatch(path),
		logger: logging.NewLoggerTo(log, logging.LoggerSettings{}),
		log:    log,
	}
}

func (w *watchedConfig) change(settings map[string]interface{}) {
	w.t.Helper()
	all := defaultConfig()
	for key, value := range settings {
		all[key] = value
	}
	writeFile(w.t, w.path, formatted(w.t, all))
}

// look checks the file once and returns whether new settings were loaded.
func (w *watchedConfig) look() (config, bool) {
	return w.watch.check(w.logger)
}

// logged is what was logged so far, without the time of each line.
func (w *watchedConfig) logged() string {
	return watchLogTime.ReplaceAllString(w.log.String(), "$1 ")
}

func TestConfigWatch_check(t *testing.T) {
	t.Run("a file that did not change", func(t *testing.T) {
		w := watchConfig(t)

		_, first := w.look()
		_, second := w.look()

		if first || second {
			t.Errorf("check() = %v, then %v, want false both times", first, second)
		}
		if got := w.logged(); got != "" {
			t.Errorf("logged %q, want nothing", got)
		}
	})

	t.Run("a changed setting is loaded once the file has stopped changing", func(t *testing.T) {
		w := watchConfig(t)
		w.change(map[string]interface{}{"show_seconds": true, "streamers": []interface{}{"alice"}})

		_, first := w.look()
		cfg, second := w.look()
		_, third := w.look()

		if first || !second || third {
			t.Errorf("check() = %v, %v, %v, want false, true, false", first, second, third)
		}
		if !cfg.ShowSeconds || len(cfg.Streamers) != 1 || cfg.Streamers[0] != "alice" {
			t.Errorf("loaded show_seconds = %v, streamers = %q, want true, [alice]", cfg.ShowSeconds, cfg.Streamers)
		}
		want := "[INFO] Config changed (show_seconds, streamers): restarting the session with the new settings\n"
		if got := w.logged(); got != want {
			t.Errorf("logged %q, want %q", got, want)
		}
	})

	t.Run("a file still being written is left alone", func(t *testing.T) {
		w := watchConfig(t)
		w.change(map[string]interface{}{"show_seconds": true})
		_, first := w.look()
		w.change(map[string]interface{}{"show_seconds": true, "show_game": false})

		_, second := w.look()
		cfg, third := w.look()

		if first || second || !third {
			t.Errorf("check() = %v, %v, %v, want false, false, true", first, second, third)
		}
		if !cfg.ShowSeconds || cfg.ShowGame {
			t.Errorf("loaded show_seconds = %v, show_game = %v, want true, false", cfg.ShowSeconds, cfg.ShowGame)
		}
	})

	t.Run("a change of layout alone is not a change", func(t *testing.T) {
		w := watchConfig(t)
		writeFile(t, w.path, "\n"+formatted(t, defaultConfig())+"\n\n")

		_, first := w.look()
		_, second := w.look()

		if first || second {
			t.Errorf("check() = %v, then %v, want false both times", first, second)
		}
		if got := w.logged(); got != "" {
			t.Errorf("logged %q, want nothing", got)
		}
	})

	t.Run("a setting the miner does not know is refused and reported once", func(t *testing.T) {
		w := watchConfig(t)
		w.change(map[string]interface{}{"chat_presence": "SOMETIMES"})

		_, first := w.look()
		_, second := w.look()
		_, third := w.look()

		if first || second || third {
			t.Errorf("check() = %v, %v, %v, want false every time", first, second, third)
		}
		want := "[ERROR] Config change ignored, the miner keeps its settings: " +
			`invalid config: chat_presence "SOMETIMES" is not one of ALWAYS, NEVER, ONLINE, OFFLINE` + "\n"
		if got := w.logged(); got != want {
			t.Errorf("logged %q, want %q", got, want)
		}
	})

	t.Run("a file that is not JSON is refused, and loaded once it is repaired", func(t *testing.T) {
		w := watchConfig(t)
		writeFile(t, w.path, `{"username": "me",`)
		_, first := w.look()
		_, second := w.look()
		w.change(map[string]interface{}{"username": "me"})

		_, third := w.look()
		cfg, fourth := w.look()

		if first || second || third || !fourth {
			t.Errorf("check() = %v, %v, %v, %v, want false, false, false, true", first, second, third, fourth)
		}
		if cfg.Username != "me" {
			t.Errorf("loaded username = %q, want me", cfg.Username)
		}
		want := "[ERROR] Config change ignored, the miner keeps its settings: invalid config: unexpected end of JSON input\n" +
			"[INFO] Config changed (username): restarting the session with the new settings\n"
		if got := w.logged(); got != want {
			t.Errorf("logged %q, want %q", got, want)
		}
	})

	t.Run("the file being completed while it is loaded is not another change", func(t *testing.T) {
		w := watchConfig(t)
		writeFile(t, w.path, `{"username": "me"}`)

		_, first := w.look()
		_, second := w.look()
		_, third := w.look()
		_, fourth := w.look()

		if first || !second || third || fourth {
			t.Errorf("check() = %v, %v, %v, %v, want false, true, false, false", first, second, third, fourth)
		}
		if got, want := readFile(t, w.path), formatted(t, withUsername("me")); got != want {
			t.Errorf("file = %q, want %q", got, want)
		}
	})

	t.Run("a file that is missing for a moment", func(t *testing.T) {
		w := watchConfig(t)
		w.watch.path = filepath.Join(t.TempDir(), "gone.json")

		_, ok := w.look()

		if ok {
			t.Error("check() = true, want false")
		}
		if got := w.logged(); got != "" {
			t.Errorf("logged %q, want nothing", got)
		}
	})
}

func withUsername(name string) map[string]interface{} {
	settings := defaultConfig()
	settings["username"] = name
	return settings
}
