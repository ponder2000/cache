package janitor

import (
	"log"
	"sync"

	"github.com/ponder2000/cache/v2/pkg/container"
)

type Pool struct {
	sync.RWMutex

	logger   *log.Logger
	option   *ConfigOption
	janitors []*Janitor
}

func NewJanitorPool(option *ConfigOption) *Pool {
	return &Pool{
		logger:   option.logger,
		option:   option,
		janitors: make([]*Janitor, 0),
	}
}

func (jp *Pool) RegisterCache(cache container.Cacher) {
	lastJanitor := jp.getCurrentJanitor()
	if lastJanitor == nil || !lastJanitor.hasCapacity(jp.option.cachePerJanitor) {

		lastJanitor = newJanitor(jp.logger)
		jp.Lock()
		jp.janitors = append(jp.janitors, lastJanitor)
		jp.Unlock()

		if jp.logger != nil {
			jp.logger.Println("Created a new Janitor, total janitors =", len(jp.janitors))
		}

		lastJanitor.registerCache(cache)
		go lastJanitor.run(jp.option.tickerInterval)
	} else {
		lastJanitor.registerCache(cache)
	}
}

// Close stops all janitor goroutines and clears the pool.
func (jp *Pool) Close() {
	jp.Lock()
	defer jp.Unlock()

	for _, j := range jp.janitors {
		j.stop()
	}
	jp.janitors = nil
}

func (jp *Pool) getCurrentJanitor() *Janitor {
	jp.RLock()
	defer jp.RUnlock()
	if len(jp.janitors) == 0 {
		return nil
	}
	lastJanitor := jp.janitors[len(jp.janitors)-1]
	return lastJanitor
}
