package main

import (
	"github.com/kWAYTV/twitch-points-miner/internal/domain"
	"github.com/kWAYTV/twitch-points-miner/internal/logging"
	"github.com/kWAYTV/twitch-points-miner/internal/miner"
)

func main() {
	cfg, configPath := loadConfig()
	if installedUpdate(cfg) {
		return
	}

	// One session per pass. A session ends the program on Ctrl+C; it returns
	// here only when config.json changed, to start again with the new settings.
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

		options := minerOptionsFrom(cfg, loggerSettings)
		options.Restart = restart
		session := miner.New(options)
		startDashboard(cfg.Dashboard, logger)
		startTelegram(cfg.Telegram)
		startMatrix(cfg.Matrix)

		if len(cfg.Streamers) > 0 {
			session.Mine(cfg.Streamers)
		} else {
			session.MineFollowers(domain.FollowersOrderDESC)
		}
		cfg = <-reloaded
	}
}
