package janitor

import (
	"errors"
	"log"
	"time"
)

type ConfigOption struct {
	cachePerJanitor int
	tickerInterval  time.Duration
	logger          *log.Logger
}

func NewConfigOption(cachePerJanitor int, tickerInterval time.Duration) (*ConfigOption, error) {
	if cachePerJanitor <= 0 {
		return nil, errors.New("cachePerJanitor must be > 0")
	}
	if tickerInterval <= 0 {
		return nil, errors.New("tickerInterval must be > 0")
	}
	return &ConfigOption{cachePerJanitor: cachePerJanitor, tickerInterval: tickerInterval}, nil
}

// SetLogger sets an optional logger. If not set, no logs are emitted.
func (c *ConfigOption) SetLogger(l *log.Logger) {
	c.logger = l
}
