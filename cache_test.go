package cache

import (
	"testing"
	"time"
)

func TestNewMapCacher(t *testing.T) {
	c := NewMapCacher(100 * time.Millisecond)

	if err := c.Set("key1", "value1"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	val, err := c.Get("key1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if val != "value1" {
		t.Errorf("Get = %v, want %v", val, "value1")
	}

	if err := c.Delete("key1"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := c.Get("key1"); err == nil {
		t.Error("Get after Delete should fail")
	}
}

func TestNewListCacher(t *testing.T) {
	c := NewListCacher(100 * time.Millisecond)

	if err := c.Add("item1"); err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	if err := c.Add("item2"); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	items, err := c.GetUnexpired()
	if err != nil {
		t.Fatalf("GetUnexpired failed: %v", err)
	}
	if len(items) != 2 {
		t.Errorf("GetUnexpired length = %d, want 2", len(items))
	}
}

func TestNewJanitorConfigOption_Valid(t *testing.T) {
	opt, err := NewJanitorConfigOption(5, time.Second)
	if err != nil {
		t.Fatalf("NewJanitorConfigOption failed: %v", err)
	}
	if opt == nil {
		t.Fatal("expected non-nil ConfigOption")
	}
}

func TestNewJanitorConfigOption_Invalid(t *testing.T) {
	_, err := NewJanitorConfigOption(0, time.Second)
	if err == nil {
		t.Error("expected error for zero cachePerJanitor")
	}

	_, err = NewJanitorConfigOption(5, 0)
	if err == nil {
		t.Error("expected error for zero tickerInterval")
	}
}

func TestIntegration_MapCacherWithJanitor(t *testing.T) {
	opt, err := NewJanitorConfigOption(10, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("NewJanitorConfigOption failed: %v", err)
	}

	pool := NewJanitorPool(opt)
	defer pool.Close()

	c := NewMapCacher(50 * time.Millisecond)
	pool.RegisterCache(c)

	c.Set("key1", "value1")
	c.Set("key2", "value2")

	if s := c.Size(); s != 2 {
		t.Errorf("Size = %d, want 2", s)
	}

	// Wait for items to expire and janitor to purge
	time.Sleep(200 * time.Millisecond)

	if s := c.SizeAll(); s != 0 {
		t.Errorf("SizeAll after janitor purge = %d, want 0", s)
	}
}

func TestIntegration_ListCacherWithJanitor(t *testing.T) {
	opt, err := NewJanitorConfigOption(10, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("NewJanitorConfigOption failed: %v", err)
	}

	pool := NewJanitorPool(opt)
	defer pool.Close()

	c := NewListCacher(50 * time.Millisecond)
	pool.RegisterCache(c)

	c.Add("item1")
	c.Add("item2")
	c.Add("item3")

	if s := c.Size(); s != 3 {
		t.Errorf("Size = %d, want 3", s)
	}

	// Wait for items to expire and janitor to purge
	time.Sleep(200 * time.Millisecond)

	if s := c.SizeAll(); s != 0 {
		t.Errorf("SizeAll after janitor purge = %d, want 0", s)
	}
}

func TestIntegration_MultiplePoolCaches(t *testing.T) {
	opt, err := NewJanitorConfigOption(2, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("NewJanitorConfigOption failed: %v", err)
	}

	pool := NewJanitorPool(opt)
	defer pool.Close()

	// Register 5 caches (should create 3 janitors with cachePerJanitor=2)
	caches := make([]interface{ SizeAll() int }, 5)
	for i := 0; i < 5; i++ {
		c := NewMapCacher(50 * time.Millisecond)
		c.Set("key", "value")
		pool.RegisterCache(c)
		caches[i] = c
	}

	// Wait for expiry and janitor purge
	time.Sleep(200 * time.Millisecond)

	for i, c := range caches {
		if s := c.SizeAll(); s != 0 {
			t.Errorf("cache[%d] SizeAll = %d, want 0", i, s)
		}
	}
}
