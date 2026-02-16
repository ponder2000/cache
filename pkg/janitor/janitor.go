package janitor

import (
	"log"
	"sync"
	"time"

	"github.com/ponder2000/cache/v2/pkg/container"
)

type Janitor struct {
	sync.RWMutex

	logger *log.Logger
	caches []container.Cacher
	done   chan struct{}
}

func newJanitor(logger *log.Logger) *Janitor {
	return &Janitor{
		logger: logger,
		caches: make([]container.Cacher, 0),
		done:   make(chan struct{}),
	}
}

func (j *Janitor) run(tickerInterval time.Duration) {
	ticker := time.NewTicker(tickerInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			start := time.Now()
			j.RLock()
			for _, cache := range j.caches {
				_ = cache.Purge()
			}
			j.RUnlock()
			if elapsed := time.Since(start); elapsed > tickerInterval && j.logger != nil {
				j.logger.Printf("Unhealthy Janitor: purge took %v, exceeding tick interval %v", elapsed, tickerInterval)
			}
		case <-j.done:
			return
		}
	}
}

func (j *Janitor) stop() {
	close(j.done)
}

func (j *Janitor) registerCache(cache container.Cacher) {
	j.Lock()
	defer j.Unlock()
	j.caches = append(j.caches, cache)
}

func (j *Janitor) hasCapacity(maxCaches int) bool {
	j.RLock()
	defer j.RUnlock()

	return len(j.caches) < maxCaches
}
