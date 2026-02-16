package list

import (
	"sync"
	"testing"
	"time"
)

func TestListCache_Add(t *testing.T) {
	c := NewListCache(100 * time.Millisecond)

	if err := c.Add("item1"); err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	if err := c.Add("item2"); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	if s := c.SizeAll(); s != 2 {
		t.Errorf("SizeAll = %d, want 2", s)
	}
}

func TestListCache_GetUnexpired(t *testing.T) {
	c := NewListCache(100 * time.Millisecond)
	c.Add("item1")
	c.Add("item2")
	c.Add("item3")

	items, err := c.GetUnexpired()
	if err != nil {
		t.Fatalf("GetUnexpired failed: %v", err)
	}
	if len(items) != 3 {
		t.Errorf("GetUnexpired length = %d, want 3", len(items))
	}
	if items[0] != "item1" || items[1] != "item2" || items[2] != "item3" {
		t.Errorf("GetUnexpired = %v, want [item1 item2 item3]", items)
	}

	// After expiry
	time.Sleep(150 * time.Millisecond)
	items, err = c.GetUnexpired()
	if err != nil {
		t.Fatalf("GetUnexpired failed: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("GetUnexpired after expiry length = %d, want 0", len(items))
	}
}

func TestListCache_Purge(t *testing.T) {
	c := NewListCache(50 * time.Millisecond)
	c.Add("item1")
	c.Add("item2")
	c.Add("item3")

	// Nothing expired yet
	purged := c.Purge()
	if purged != 0 {
		t.Errorf("Purge before expiry = %d, want 0", purged)
	}

	time.Sleep(100 * time.Millisecond)
	purged = c.Purge()
	if purged != 3 {
		t.Errorf("Purge = %d, want 3", purged)
	}
	if c.SizeAll() != 0 {
		t.Errorf("SizeAll after purge = %d, want 0", c.SizeAll())
	}
}

func TestListCache_PurgePartial(t *testing.T) {
	c := NewListCache(50 * time.Millisecond)
	c.Add("item1")
	c.Add("item2")

	time.Sleep(60 * time.Millisecond)

	// Add more items after the first batch expired
	c.Add("item3")
	c.Add("item4")

	purged := c.Purge()
	if purged != 2 {
		t.Errorf("Purge partial = %d, want 2", purged)
	}
	if s := c.Size(); s != 2 {
		t.Errorf("Size after partial purge = %d, want 2", s)
	}
	if s := c.SizeAll(); s != 2 {
		t.Errorf("SizeAll after partial purge = %d, want 2", s)
	}
}

func TestListCache_Size(t *testing.T) {
	c := NewListCache(50 * time.Millisecond)
	c.Add("item1")
	c.Add("item2")

	if s := c.Size(); s != 2 {
		t.Errorf("Size = %d, want 2", s)
	}
	if s := c.SizeAll(); s != 2 {
		t.Errorf("SizeAll = %d, want 2", s)
	}

	time.Sleep(100 * time.Millisecond)
	if s := c.Size(); s != 0 {
		t.Errorf("Size after expiry = %d, want 0", s)
	}
	// SizeAll still counts expired items
	if s := c.SizeAll(); s != 2 {
		t.Errorf("SizeAll after expiry = %d, want 2", s)
	}
}

func TestListCache_Concurrent(t *testing.T) {
	c := NewListCache(time.Second)
	var wg sync.WaitGroup

	// Concurrent adds
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c.Add(i)
		}(i)
	}
	wg.Wait()

	if s := c.Size(); s != 100 {
		t.Errorf("Size after concurrent adds = %d, want 100", s)
	}

	// Concurrent mixed operations
	for i := 0; i < 50; i++ {
		wg.Add(4)
		go func(i int) {
			defer wg.Done()
			c.Add(i + 100)
		}(i)
		go func() {
			defer wg.Done()
			c.GetUnexpired()
		}()
		go func() {
			defer wg.Done()
			c.Purge()
		}()
		go func() {
			defer wg.Done()
			c.Size()
		}()
	}
	wg.Wait()
}

func TestListCache_EmptyPurge(t *testing.T) {
	c := NewListCache(time.Second)
	if purged := c.Purge(); purged != 0 {
		t.Errorf("Purge on empty cache = %d, want 0", purged)
	}
}

func TestListCache_EmptySize(t *testing.T) {
	c := NewListCache(time.Second)
	if s := c.Size(); s != 0 {
		t.Errorf("Size of empty cache = %d, want 0", s)
	}
	if s := c.SizeAll(); s != 0 {
		t.Errorf("SizeAll of empty cache = %d, want 0", s)
	}
}

func TestListCache_EmptyGetUnexpired(t *testing.T) {
	c := NewListCache(time.Second)
	items, err := c.GetUnexpired()
	if err != nil {
		t.Fatalf("GetUnexpired failed: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("GetUnexpired on empty = %d, want 0", len(items))
	}
}

func TestListCache_OrderPreservation(t *testing.T) {
	c := NewListCache(time.Second)
	for i := 0; i < 10; i++ {
		c.Add(i)
	}

	items, err := c.GetUnexpired()
	if err != nil {
		t.Fatalf("GetUnexpired failed: %v", err)
	}
	for i, item := range items {
		if item != i {
			t.Errorf("items[%d] = %v, want %d", i, item, i)
		}
	}
}

func TestListCache_AddAfterPurge(t *testing.T) {
	c := NewListCache(50 * time.Millisecond)
	c.Add("old1")
	c.Add("old2")

	time.Sleep(100 * time.Millisecond)
	c.Purge()

	// Add new items after purge
	c.Add("new1")
	c.Add("new2")

	if s := c.Size(); s != 2 {
		t.Errorf("Size after add-purge-add = %d, want 2", s)
	}

	items, err := c.GetUnexpired()
	if err != nil {
		t.Fatalf("GetUnexpired failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("GetUnexpired length = %d, want 2", len(items))
	}
	if items[0] != "new1" || items[1] != "new2" {
		t.Errorf("GetUnexpired = %v, want [new1 new2]", items)
	}
}

func TestListCache_MultiplePurgeCycles(t *testing.T) {
	c := NewListCache(50 * time.Millisecond)

	// Cycle 1
	c.Add("c1_1")
	c.Add("c1_2")
	time.Sleep(100 * time.Millisecond)
	purged := c.Purge()
	if purged != 2 {
		t.Errorf("Purge cycle 1 = %d, want 2", purged)
	}

	// Cycle 2
	c.Add("c2_1")
	time.Sleep(100 * time.Millisecond)
	purged = c.Purge()
	if purged != 1 {
		t.Errorf("Purge cycle 2 = %d, want 1", purged)
	}

	if c.SizeAll() != 0 {
		t.Errorf("SizeAll after cycles = %d, want 0", c.SizeAll())
	}
}

func TestListCache_DifferentDataTypes(t *testing.T) {
	c := NewListCache(time.Second)
	c.Add("string")
	c.Add(42)
	c.Add(3.14)
	c.Add(true)
	c.Add(nil)
	c.Add([]int{1, 2})

	items, err := c.GetUnexpired()
	if err != nil {
		t.Fatalf("GetUnexpired failed: %v", err)
	}
	if len(items) != 6 {
		t.Errorf("GetUnexpired length = %d, want 6", len(items))
	}
	if items[0] != "string" {
		t.Errorf("items[0] = %v, want string", items[0])
	}
	if items[1] != 42 {
		t.Errorf("items[1] = %v, want 42", items[1])
	}
	if items[4] != nil {
		t.Errorf("items[4] = %v, want nil", items[4])
	}
}

func TestListCache_GetUnexpiredPartialExpiry(t *testing.T) {
	c := NewListCache(50 * time.Millisecond)
	c.Add("old1")
	c.Add("old2")

	time.Sleep(60 * time.Millisecond)

	c.Add("new1")
	c.Add("new2")

	items, err := c.GetUnexpired()
	if err != nil {
		t.Fatalf("GetUnexpired failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("GetUnexpired length = %d, want 2", len(items))
	}
	if items[0] != "new1" || items[1] != "new2" {
		t.Errorf("GetUnexpired = %v, want [new1 new2]", items)
	}
}
