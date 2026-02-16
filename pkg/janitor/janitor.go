package janitor

import (
	"log"
	"sync"
	"time"

	"github.com/ponder2000/cache/pkg/container"
)

type Janitor struct {
	sync.RWMutex

	logger *log.Logger
	caches []container.Cacher
}

func newJanitor(logger *log.Logger) *Janitor {
	return &Janitor{
		logger: logger,
		caches: make([]container.Cacher, 0),
	}
}

func (j *Janitor) run(tickerInterval time.Duration) {
	ticker := time.NewTicker(tickerInterval)

	for {
		<-ticker.C
		j.RLock()
		for _, cache := range j.caches {
			_ = cache.Purge()
		}
		j.RUnlock()

		if len(ticker.C) > 0 && j.logger != nil {
			j.logger.Println("Unhealthy Janitor option. Ticker rate is more than cache purging rate")
		}
	}
}

func (j *Janitor) registerCache(cache container.Cacher) {
	j.Lock()
	defer j.Unlock()
	j.caches = append(j.caches, cache)
}

func (j *Janitor) hasCapacity(maxCaches int) bool {
	j.RLock()
	defer j.RUnlock()

	if len(j.caches) < maxCaches {
		return true
	}
	return false
}
