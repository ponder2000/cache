package keyvalue

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestMapCache_AddAndGet(t *testing.T) {
	c := NewMapCache(100 * time.Millisecond)

	if err := c.Add("key1", "value1"); err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	val, err := c.Get("key1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if val != "value1" {
		t.Errorf("Get = %v, want %v", val, "value1")
	}

	// Duplicate add should fail
	if err := c.Add("key1", "value2"); err == nil {
		t.Error("Add duplicate key should fail")
	}

	// Add after expiry should succeed
	time.Sleep(150 * time.Millisecond)
	if err := c.Add("key1", "value3"); err != nil {
		t.Fatalf("Add after expiry failed: %v", err)
	}
	val, err = c.Get("key1")
	if err != nil {
		t.Fatalf("Get after re-add failed: %v", err)
	}
	if val != "value3" {
		t.Errorf("Get = %v, want %v", val, "value3")
	}
}

func TestMapCache_Set(t *testing.T) {
	c := NewMapCache(100 * time.Millisecond)

	if err := c.Set("key1", "value1"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Overwrite with Set
	if err := c.Set("key1", "value2"); err != nil {
		t.Fatalf("Set overwrite failed: %v", err)
	}
	val, err := c.Get("key1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if val != "value2" {
		t.Errorf("Get = %v, want %v", val, "value2")
	}
}

func TestMapCache_GetNonExistent(t *testing.T) {
	c := NewMapCache(100 * time.Millisecond)
	_, err := c.Get("missing")
	if err == nil {
		t.Error("Get non-existent key should fail")
	}
}

func TestMapCache_GetExpired(t *testing.T) {
	c := NewMapCache(50 * time.Millisecond)
	c.Set("key1", "value1")
	time.Sleep(100 * time.Millisecond)
	_, err := c.Get("key1")
	if err == nil {
		t.Error("Get expired key should fail")
	}
}

func TestMapCache_Delete(t *testing.T) {
	c := NewMapCache(time.Second)

	c.Set("key1", "value1")
	if err := c.Delete("key1"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	_, err := c.Get("key1")
	if err == nil {
		t.Error("Get after Delete should fail")
	}

	// Delete non-existent
	if err := c.Delete("missing"); err == nil {
		t.Error("Delete non-existent key should fail")
	}
}

func TestMapCache_Purge(t *testing.T) {
	c := NewMapCache(50 * time.Millisecond)
	c.Set("key1", "value1")
	c.Set("key2", "value2")
	c.Set("key3", "value3")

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

func TestMapCache_Size(t *testing.T) {
	c := NewMapCache(50 * time.Millisecond)
	c.Set("key1", "value1")
	c.Set("key2", "value2")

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

func TestMapCache_GetUnexpired(t *testing.T) {
	c := NewMapCache(50 * time.Millisecond)
	c.Set("key1", "value1")
	c.Set("key2", "value2")

	unexpired, err := c.GetUnexpired()
	if err != nil {
		t.Fatalf("GetUnexpired failed: %v", err)
	}
	if len(unexpired) != 2 {
		t.Errorf("GetUnexpired length = %d, want 2", len(unexpired))
	}

	time.Sleep(100 * time.Millisecond)
	unexpired, err = c.GetUnexpired()
	if err != nil {
		t.Fatalf("GetUnexpired failed: %v", err)
	}
	if len(unexpired) != 0 {
		t.Errorf("GetUnexpired after expiry length = %d, want 0", len(unexpired))
	}
}

func TestMapCache_Concurrent(t *testing.T) {
	c := NewMapCache(time.Second)
	var wg sync.WaitGroup

	// Concurrent writes
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c.Set(fmt.Sprintf("key%d", i), i)
		}(i)
	}
	wg.Wait()

	if s := c.Size(); s != 100 {
		t.Errorf("Size after concurrent writes = %d, want 100", s)
	}

	// Concurrent reads
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c.Get(fmt.Sprintf("key%d", i))
		}(i)
	}
	wg.Wait()

	// Concurrent mixed operations (Set, Get, Purge, Delete, Size)
	for i := 0; i < 50; i++ {
		wg.Add(5)
		go func(i int) {
			defer wg.Done()
			c.Set(fmt.Sprintf("mix%d", i), i)
		}(i)
		go func(i int) {
			defer wg.Done()
			c.Get(fmt.Sprintf("key%d", i))
		}(i)
		go func() {
			defer wg.Done()
			c.Purge()
		}()
		go func() {
			defer wg.Done()
			c.Size()
		}()
		go func(i int) {
			defer wg.Done()
			c.Delete(fmt.Sprintf("key%d", i))
		}(i)
	}
	wg.Wait()
}

func TestMapCache_EmptyPurge(t *testing.T) {
	c := NewMapCache(time.Second)
	if purged := c.Purge(); purged != 0 {
		t.Errorf("Purge on empty cache = %d, want 0", purged)
	}
}

func TestMapCache_EmptySize(t *testing.T) {
	c := NewMapCache(time.Second)
	if s := c.Size(); s != 0 {
		t.Errorf("Size of empty cache = %d, want 0", s)
	}
	if s := c.SizeAll(); s != 0 {
		t.Errorf("SizeAll of empty cache = %d, want 0", s)
	}
}

func TestMapCache_EmptyGetUnexpired(t *testing.T) {
	c := NewMapCache(time.Second)
	result, err := c.GetUnexpired()
	if err != nil {
		t.Fatalf("GetUnexpired failed: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("GetUnexpired on empty = %d, want 0", len(result))
	}
}

func TestMapCache_PurgePartial(t *testing.T) {
	c := NewMapCache(50 * time.Millisecond)
	c.Set("key1", "value1")
	c.Set("key2", "value2")

	time.Sleep(60 * time.Millisecond)

	// Add more items after first batch expired
	c.Set("key3", "value3")
	c.Set("key4", "value4")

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

func TestMapCache_DifferentDataTypes(t *testing.T) {
	c := NewMapCache(time.Second)

	c.Set("string", "hello")
	c.Set("int", 42)
	c.Set("float", 3.14)
	c.Set("bool", true)
	c.Set("slice", []int{1, 2, 3})
	c.Set("nil", nil)

	tests := []struct {
		key  string
		want any
	}{
		{"string", "hello"},
		{"int", 42},
		{"float", 3.14},
		{"bool", true},
		{"nil", nil},
	}
	for _, tt := range tests {
		val, err := c.Get(tt.key)
		if err != nil {
			t.Fatalf("Get(%q) failed: %v", tt.key, err)
		}
		if val != tt.want {
			t.Errorf("Get(%q) = %v, want %v", tt.key, val, tt.want)
		}
	}
}

func TestMapCache_SetAfterDelete(t *testing.T) {
	c := NewMapCache(time.Second)
	c.Set("key1", "original")
	c.Delete("key1")

	if err := c.Set("key1", "new"); err != nil {
		t.Fatalf("Set after Delete failed: %v", err)
	}
	val, err := c.Get("key1")
	if err != nil {
		t.Fatalf("Get after Set failed: %v", err)
	}
	if val != "new" {
		t.Errorf("Get = %v, want %v", val, "new")
	}
}

func TestMapCache_AddAfterDelete(t *testing.T) {
	c := NewMapCache(time.Second)
	c.Set("key1", "original")
	c.Delete("key1")

	// Add should succeed after delete since key no longer exists
	if err := c.Add("key1", "new"); err != nil {
		t.Fatalf("Add after Delete failed: %v", err)
	}
	val, err := c.Get("key1")
	if err != nil {
		t.Fatalf("Get after Add failed: %v", err)
	}
	if val != "new" {
		t.Errorf("Get = %v, want %v", val, "new")
	}
}

func TestMapCache_MultiplePurgeCycles(t *testing.T) {
	c := NewMapCache(50 * time.Millisecond)

	// Cycle 1
	c.Set("key1", "value1")
	time.Sleep(100 * time.Millisecond)
	purged := c.Purge()
	if purged != 1 {
		t.Errorf("Purge cycle 1 = %d, want 1", purged)
	}

	// Cycle 2
	c.Set("key2", "value2")
	c.Set("key3", "value3")
	time.Sleep(100 * time.Millisecond)
	purged = c.Purge()
	if purged != 2 {
		t.Errorf("Purge cycle 2 = %d, want 2", purged)
	}
	if c.SizeAll() != 0 {
		t.Errorf("SizeAll after cycle 2 = %d, want 0", c.SizeAll())
	}
}

func TestMapCache_GetUnexpiredValues(t *testing.T) {
	c := NewMapCache(time.Second)
	c.Set("a", 1)
	c.Set("b", "two")
	c.Set("c", 3.0)

	result, err := c.GetUnexpired()
	if err != nil {
		t.Fatalf("GetUnexpired failed: %v", err)
	}
	if len(result) != 3 {
		t.Fatalf("GetUnexpired length = %d, want 3", len(result))
	}
	if result["a"] != 1 {
		t.Errorf("result[a] = %v, want 1", result["a"])
	}
	if result["b"] != "two" {
		t.Errorf("result[b] = %v, want two", result["b"])
	}
	if result["c"] != 3.0 {
		t.Errorf("result[c] = %v, want 3.0", result["c"])
	}
}

func TestMapCache_SizeAfterPurge(t *testing.T) {
	c := NewMapCache(50 * time.Millisecond)
	c.Set("key1", "value1")
	c.Set("key2", "value2")

	time.Sleep(100 * time.Millisecond)
	c.Purge()

	// After purge, both Size and SizeAll should be 0
	if s := c.Size(); s != 0 {
		t.Errorf("Size after purge = %d, want 0", s)
	}
	if s := c.SizeAll(); s != 0 {
		t.Errorf("SizeAll after purge = %d, want 0", s)
	}
}

func TestMapCache_ConcurrentAdd(t *testing.T) {
	c := NewMapCache(time.Second)
	var wg sync.WaitGroup

	// Multiple goroutines try to Add the same key — only one should succeed
	successes := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			err := c.Add("contested", i)
			if err == nil {
				successes <- true
			}
		}(i)
	}
	wg.Wait()
	close(successes)

	count := 0
	for range successes {
		count++
	}
	if count != 1 {
		t.Errorf("concurrent Add successes = %d, want 1", count)
	}
}

func TestMapCache_DeleteExpired(t *testing.T) {
	c := NewMapCache(50 * time.Millisecond)
	c.Set("key1", "value1")
	time.Sleep(100 * time.Millisecond)

	// Delete should still work on an expired key (it's still in the map)
	if err := c.Delete("key1"); err != nil {
		t.Fatalf("Delete expired key failed: %v", err)
	}
	if s := c.SizeAll(); s != 0 {
		t.Errorf("SizeAll after delete expired = %d, want 0", s)
	}
}
