package main

import (
	"time"

	"github.com/kWAYTV/twitch-points-miner/internal/domain"
	"github.com/kWAYTV/twitch-points-miner/internal/logging"
	"github.com/kWAYTV/twitch-points-miner/internal/miner"
	"github.com/kWAYTV/twitch-points-miner/internal/stoppable"
)

func main() {
	cfg, configPath := loadConfig()
	if installedUpdate(cfg) {
		return
	}

	// One set of settings per pass. A session ends the program on Ctrl+C; the
	// pass ends only when config.json changed, to start again with the new
	// settings.
	watch := newConfigWatch(configPath)
	for {
		loggerSettings := loggerSettingsFrom(cfg)
		logger := logging.NewLogger(loggerSettings, cfg.Username)
		applyTimezoneOverride(cfg.Timezone, logger)

		reloaded := make(chan config, 1)
		restart := make(chan struct{})
		go func() {
			reloaded <- watch.next(logger, configPollInterval)
			close(restart)
		}()

		startDashboard(cfg.Dashboard, logger)
		startTelegram(cfg.Telegram)
		startMatrix(cfg.Matrix)

		options := minerOptionsFrom(cfg, loggerSettings)
		options.Restart = restart
		mine := func() error {
			session := miner.New(options, logger)
			if len(cfg.Streamers) > 0 {
				return session.Mine(cfg.Streamers)
			}
			return session.MineFollowers(domain.FollowersOrderDESC)
		}
		keepTrying(mine, logger, func(d time.Duration) bool { return stoppable.Wait(d, restart) })
		cfg = <-reloaded
		logger.Close()
	}
}
