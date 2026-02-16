package list

import (
	"sync"
	"time"

	"github.com/ponder2000/cache/v2/pkg/core"
)

type listCache struct {
	sync.RWMutex

	expirationDuration time.Duration
	items              []*core.Item
}

func NewListCache(expirationDuration time.Duration) *listCache {
	return &listCache{items: []*core.Item{}, expirationDuration: expirationDuration}
}

// unsafeGetLatestExpirationIndex returns the index of the last expired item
// from the front of the list. Returns -1 if no items are expired.
// Assumes items are ordered by creation time (FIFO) and share the same TTL,
// so items at the front always expire first.
func (l *listCache) unsafeGetLatestExpirationIndex() int {
	expirationTime := time.Now()
	expirationIndex := -1
	for index, item := range l.items {
		if item.IsExpired(expirationTime) {
			expirationIndex = index
		} else {
			break
		}
	}
	return expirationIndex
}

func (l *listCache) Purge() int {
	l.Lock()
	defer l.Unlock()

	expirationIndex := l.unsafeGetLatestExpirationIndex()
	if expirationIndex < 0 {
		return 0
	}

	// Nil out pointers in the purged portion to allow GC of Item objects,
	// since the underlying array still holds these references after re-slicing.
	for i := 0; i <= expirationIndex; i++ {
		l.items[i] = nil
	}
	l.items = l.items[expirationIndex+1:]
	return expirationIndex + 1
}

func (l *listCache) Size() int {
	l.RLock()
	defer l.RUnlock()

	expiredCnt := l.unsafeGetLatestExpirationIndex() + 1
	return len(l.items) - expiredCnt
}

func (l *listCache) SizeAll() int {
	l.RLock()
	defer l.RUnlock()

	return len(l.items)
}

func (l *listCache) Add(d any) error {
	item, e := core.NewItemPtr(d, l.expirationDuration)
	if e != nil {
		return e
	}

	l.Lock()
	defer l.Unlock()

	l.items = append(l.items, item)
	return nil
}

func (l *listCache) GetUnexpired() ([]any, error) {
	l.RLock()
	defer l.RUnlock()

	latestExpiredIndex := l.unsafeGetLatestExpirationIndex()

	remaining := l.items[latestExpiredIndex+1:]
	res := make([]any, 0, len(remaining))
	for _, item := range remaining {
		res = append(res, item.GetData())
	}

	return res, nil
}
