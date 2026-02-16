package janitor

import (
	"sync"
	"testing"
	"time"
)

// mockCache implements container.Cacher for testing
type mockCache struct {
	mu         sync.Mutex
	purgeCount int
}

func (m *mockCache) Purge() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.purgeCount++
	return 0
}

func (m *mockCache) Size() int    { return 0 }
func (m *mockCache) SizeAll() int { return 0 }

func (m *mockCache) getPurgeCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.purgeCount
}

func newTestConfig(cachePerJanitor int) *ConfigOption {
	opt, _ := NewConfigOption(cachePerJanitor, 50*time.Millisecond)
	return opt
}

func TestPool_RegisterCache(t *testing.T) {
	pool := NewJanitorPool(newTestConfig(2))
	defer pool.Close()

	cache := &mockCache{}
	pool.RegisterCache(cache)

	pool.RLock()
	janitorCount := len(pool.janitors)
	pool.RUnlock()

	if janitorCount != 1 {
		t.Errorf("janitor count = %d, want 1", janitorCount)
	}
}

func TestPool_MultipleJanitors(t *testing.T) {
	pool := NewJanitorPool(newTestConfig(2))
	defer pool.Close()

	// Register 3 caches with capacity of 2 per janitor -> should create 2 janitors
	for i := 0; i < 3; i++ {
		pool.RegisterCache(&mockCache{})
	}

	pool.RLock()
	janitorCount := len(pool.janitors)
	pool.RUnlock()

	if janitorCount != 2 {
		t.Errorf("janitor count = %d, want 2", janitorCount)
	}
}

func TestPool_JanitorDistribution(t *testing.T) {
	pool := NewJanitorPool(newTestConfig(3))
	defer pool.Close()

	// Register 7 caches with capacity of 3 -> should create 3 janitors (3+3+1)
	for i := 0; i < 7; i++ {
		pool.RegisterCache(&mockCache{})
	}

	pool.RLock()
	janitorCount := len(pool.janitors)
	pool.RUnlock()

	if janitorCount != 3 {
		t.Errorf("janitor count = %d, want 3", janitorCount)
	}
}

func TestPool_ExactCapacity(t *testing.T) {
	pool := NewJanitorPool(newTestConfig(3))
	defer pool.Close()

	// Register exactly 3 caches -> should only need 1 janitor
	for i := 0; i < 3; i++ {
		pool.RegisterCache(&mockCache{})
	}

	pool.RLock()
	janitorCount := len(pool.janitors)
	pool.RUnlock()

	if janitorCount != 1 {
		t.Errorf("janitor count = %d, want 1", janitorCount)
	}

	// Adding one more should create a second janitor
	pool.RegisterCache(&mockCache{})

	pool.RLock()
	janitorCount = len(pool.janitors)
	pool.RUnlock()

	if janitorCount != 2 {
		t.Errorf("janitor count after overflow = %d, want 2", janitorCount)
	}
}

func TestPool_JanitorPurges(t *testing.T) {
	pool := NewJanitorPool(newTestConfig(5))
	defer pool.Close()

	cache := &mockCache{}
	pool.RegisterCache(cache)

	// Wait for at least 2 ticks (50ms each)
	time.Sleep(150 * time.Millisecond)

	if count := cache.getPurgeCount(); count < 2 {
		t.Errorf("purge count = %d, want >= 2", count)
	}
}

func TestPool_MultipleCachesPurged(t *testing.T) {
	pool := NewJanitorPool(newTestConfig(5))
	defer pool.Close()

	caches := make([]*mockCache, 3)
	for i := range caches {
		caches[i] = &mockCache{}
		pool.RegisterCache(caches[i])
	}

	// Wait for at least 2 ticks
	time.Sleep(150 * time.Millisecond)

	for i, c := range caches {
		if count := c.getPurgeCount(); count < 2 {
			t.Errorf("cache[%d] purge count = %d, want >= 2", i, count)
		}
	}
}

func TestPool_Close(t *testing.T) {
	pool := NewJanitorPool(newTestConfig(5))

	cache := &mockCache{}
	pool.RegisterCache(cache)

	// Wait for some purges
	time.Sleep(100 * time.Millisecond)

	pool.Close()

	// Wait for any in-flight purge to complete before recording baseline
	time.Sleep(100 * time.Millisecond)

	// Record purge count after close
	countAfterClose := cache.getPurgeCount()

	// Wait and verify no more purges happen
	time.Sleep(150 * time.Millisecond)
	countLater := cache.getPurgeCount()

	if countLater != countAfterClose {
		t.Errorf("purge count increased after Close: %d -> %d", countAfterClose, countLater)
	}

	pool.RLock()
	janitorCount := len(pool.janitors)
	pool.RUnlock()

	if janitorCount != 0 {
		t.Errorf("janitors after close = %d, want 0", janitorCount)
	}
}

func TestPool_CloseEmpty(t *testing.T) {
	pool := NewJanitorPool(newTestConfig(5))
	// Closing an empty pool should not panic
	pool.Close()

	pool.RLock()
	janitorCount := len(pool.janitors)
	pool.RUnlock()

	if janitorCount != 0 {
		t.Errorf("janitors after close = %d, want 0", janitorCount)
	}
}

func TestPool_ConcurrentRegister(t *testing.T) {
	pool := NewJanitorPool(newTestConfig(2))
	defer pool.Close()

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pool.RegisterCache(&mockCache{})
		}()
	}
	wg.Wait()

	pool.RLock()
	janitorCount := len(pool.janitors)
	pool.RUnlock()

	// With 20 caches and capacity 2, we need at least 10 janitors
	if janitorCount < 10 {
		t.Errorf("janitor count = %d, want >= 10", janitorCount)
	}
}

func TestJanitor_HasCapacity(t *testing.T) {
	j := newJanitor(nil)

	if !j.hasCapacity(2) {
		t.Error("empty janitor should have capacity")
	}

	j.registerCache(&mockCache{})
	if !j.hasCapacity(2) {
		t.Error("janitor with 1 cache should have capacity for 2")
	}

	j.registerCache(&mockCache{})
	if j.hasCapacity(2) {
		t.Error("janitor with 2 caches should not have capacity for 2")
	}
}

func TestJanitor_HasCapacity_One(t *testing.T) {
	j := newJanitor(nil)

	if !j.hasCapacity(1) {
		t.Error("empty janitor should have capacity for 1")
	}

	j.registerCache(&mockCache{})
	if j.hasCapacity(1) {
		t.Error("janitor with 1 cache should not have capacity for 1")
	}
}

func TestJanitor_RegisterMultipleCaches(t *testing.T) {
	j := newJanitor(nil)

	for i := 0; i < 5; i++ {
		j.registerCache(&mockCache{})
	}

	j.RLock()
	count := len(j.caches)
	j.RUnlock()

	if count != 5 {
		t.Errorf("cache count = %d, want 5", count)
	}
}

func TestJanitor_Stop(t *testing.T) {
	j := newJanitor(nil)
	j.registerCache(&mockCache{})

	go j.run(50 * time.Millisecond)
	time.Sleep(100 * time.Millisecond)

	// Stop should not block or panic
	j.stop()

	// Give goroutine time to exit
	time.Sleep(100 * time.Millisecond)
}

func TestJanitor_RunPurgesCaches(t *testing.T) {
	j := newJanitor(nil)
	cache := &mockCache{}
	j.registerCache(cache)

	go j.run(50 * time.Millisecond)
	defer j.stop()

	time.Sleep(150 * time.Millisecond)

	if count := cache.getPurgeCount(); count < 2 {
		t.Errorf("purge count = %d, want >= 2", count)
	}
}
