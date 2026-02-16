package janitor

import (
	"log"
	"time"
)

type ConfigOption struct {
	cachePerJanitor int
	tickerInterval  time.Duration
	logger          *log.Logger
}

func NewConfigOption(cachePerJanitor int, tickerInterval time.Duration) *ConfigOption {
	return &ConfigOption{cachePerJanitor: cachePerJanitor, tickerInterval: tickerInterval}
}

// SetLogger sets an optional logger. If not set, no logs are emitted.
func (c *ConfigOption) SetLogger(l *log.Logger) {
	c.logger = l
}
