package janitor

import (
	"log"
	"os"
	"testing"
	"time"
)

func TestNewConfigOption_Valid(t *testing.T) {
	opt, err := NewConfigOption(5, time.Second)
	if err != nil {
		t.Fatalf("NewConfigOption failed: %v", err)
	}
	if opt.cachePerJanitor != 5 {
		t.Errorf("cachePerJanitor = %d, want 5", opt.cachePerJanitor)
	}
	if opt.tickerInterval != time.Second {
		t.Errorf("tickerInterval = %v, want %v", opt.tickerInterval, time.Second)
	}
	if opt.logger != nil {
		t.Error("logger should be nil by default")
	}
}

func TestNewConfigOption_InvalidCachePerJanitor(t *testing.T) {
	tests := []struct {
		name            string
		cachePerJanitor int
	}{
		{"zero", 0},
		{"negative", -1},
		{"large_negative", -100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opt, err := NewConfigOption(tt.cachePerJanitor, time.Second)
			if err == nil {
				t.Error("expected error for invalid cachePerJanitor")
			}
			if opt != nil {
				t.Error("expected nil ConfigOption on error")
			}
		})
	}
}

func TestNewConfigOption_InvalidTickerInterval(t *testing.T) {
	tests := []struct {
		name           string
		tickerInterval time.Duration
	}{
		{"zero", 0},
		{"negative", -time.Second},
		{"negative_small", -time.Nanosecond},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opt, err := NewConfigOption(5, tt.tickerInterval)
			if err == nil {
				t.Error("expected error for invalid tickerInterval")
			}
			if opt != nil {
				t.Error("expected nil ConfigOption on error")
			}
		})
	}
}

func TestNewConfigOption_SmallestValid(t *testing.T) {
	opt, err := NewConfigOption(1, time.Nanosecond)
	if err != nil {
		t.Fatalf("NewConfigOption failed: %v", err)
	}
	if opt.cachePerJanitor != 1 {
		t.Errorf("cachePerJanitor = %d, want 1", opt.cachePerJanitor)
	}
	if opt.tickerInterval != time.Nanosecond {
		t.Errorf("tickerInterval = %v, want %v", opt.tickerInterval, time.Nanosecond)
	}
}

func TestConfigOption_SetLogger(t *testing.T) {
	opt, err := NewConfigOption(5, time.Second)
	if err != nil {
		t.Fatalf("NewConfigOption failed: %v", err)
	}

	logger := log.New(os.Stderr, "test: ", log.LstdFlags)
	opt.SetLogger(logger)

	if opt.logger != logger {
		t.Error("SetLogger did not set the logger")
	}
}

func TestConfigOption_SetLoggerNil(t *testing.T) {
	opt, err := NewConfigOption(5, time.Second)
	if err != nil {
		t.Fatalf("NewConfigOption failed: %v", err)
	}

	// Setting logger then clearing it
	logger := log.New(os.Stderr, "test: ", log.LstdFlags)
	opt.SetLogger(logger)
	opt.SetLogger(nil)

	if opt.logger != nil {
		t.Error("SetLogger(nil) did not clear the logger")
	}
}
