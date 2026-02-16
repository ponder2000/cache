package core

import (
	"reflect"
	"testing"
	"time"
)

func TestItem_GetData(t *testing.T) {
	type fields struct {
		data               any
		createdOn          time.Time
		expiredOn          time.Time
		expirationDuration time.Duration
	}
	tests := []struct {
		name   string
		fields fields
		want   any
	}{
		{
			name:   "item1",
			fields: fields{data: "some data 1"},
			want:   "some data 1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i := &Item{
				data:               tt.fields.data,
				createdOn:          tt.fields.createdOn,
				expiredOn:          tt.fields.expiredOn,
				expirationDuration: tt.fields.expirationDuration,
			}
			if got := i.GetData(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetData() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestItem_IsExpired(t *testing.T) {
	now := time.Now()

	type fields struct {
		data               any
		createdOn          time.Time
		expiredOn          time.Time
		expirationDuration time.Duration
	}
	type args struct {
		expirationTime time.Time
	}
	tests := []struct {
		name   string
		fields fields
		args   args
		want   bool
	}{
		{name: "1", fields: fields{expiredOn: now.Add(4 * time.Second)}, args: struct{ expirationTime time.Time }{expirationTime: now.Add(5 * time.Second)}, want: true},
		{name: "2", fields: fields{expiredOn: now.Add(10 * time.Second)}, args: struct{ expirationTime time.Time }{expirationTime: now.Add(5 * time.Second)}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i := &Item{
				data:               tt.fields.data,
				createdOn:          tt.fields.createdOn,
				expiredOn:          tt.fields.expiredOn,
				expirationDuration: tt.fields.expirationDuration,
			}
			if got := i.IsExpired(tt.args.expirationTime); got != tt.want {
				t.Errorf("IsExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestItem_IsExpired_ExactBoundary(t *testing.T) {
	now := time.Now()
	i := &Item{expiredOn: now}

	// Checking at exactly the expiration time should NOT be expired
	// (IsExpired uses After, which is strictly after)
	if i.IsExpired(now) {
		t.Error("IsExpired at exact boundary should be false")
	}

	// One nanosecond after should be expired
	if !i.IsExpired(now.Add(time.Nanosecond)) {
		t.Error("IsExpired 1ns after boundary should be true")
	}
}

func TestItem_GetData_DifferentTypes(t *testing.T) {
	tests := []struct {
		name string
		data any
	}{
		{"string", "hello"},
		{"int", 42},
		{"float", 3.14},
		{"bool", true},
		{"nil", nil},
		{"slice", []int{1, 2, 3}},
		{"struct", struct{ Name string }{"test"}},
		{"map", map[string]int{"a": 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i := &Item{data: tt.data}
			if got := i.GetData(); !reflect.DeepEqual(got, tt.data) {
				t.Errorf("GetData() = %v, want %v", got, tt.data)
			}
		})
	}
}

func TestNewItemPtr_Valid(t *testing.T) {
	before := time.Now()
	item, err := NewItemPtr("data", time.Second)
	after := time.Now()

	if err != nil {
		t.Fatalf("NewItemPtr failed: %v", err)
	}
	if item.GetData() != "data" {
		t.Errorf("data = %v, want %v", item.GetData(), "data")
	}
	if item.createdOn.Before(before) || item.createdOn.After(after) {
		t.Errorf("createdOn %v not between %v and %v", item.createdOn, before, after)
	}
	if item.expirationDuration != time.Second {
		t.Errorf("expirationDuration = %v, want %v", item.expirationDuration, time.Second)
	}
	expectedExpiry := item.createdOn.Add(time.Second)
	if !item.expiredOn.Equal(expectedExpiry) {
		t.Errorf("expiredOn = %v, want %v", item.expiredOn, expectedExpiry)
	}
}

func TestNewItemPtr_InvalidDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
	}{
		{"zero", 0},
		{"negative", -time.Second},
		{"negative_small", -time.Nanosecond},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item, err := NewItemPtr("data", tt.duration)
			if err == nil {
				t.Error("expected error for invalid duration")
			}
			if item != nil {
				t.Error("expected nil item for invalid duration")
			}
		})
	}
}

func TestNewItemPtr_SmallestValidDuration(t *testing.T) {
	item, err := NewItemPtr("data", time.Nanosecond)
	if err != nil {
		t.Fatalf("NewItemPtr failed for 1ns: %v", err)
	}
	if item.expirationDuration != time.Nanosecond {
		t.Errorf("expirationDuration = %v, want %v", item.expirationDuration, time.Nanosecond)
	}
}

func TestNewItem_Valid(t *testing.T) {
	item, err := NewItem("data", time.Second)
	if err != nil {
		t.Fatalf("NewItem failed: %v", err)
	}
	if item.GetData() != "data" {
		t.Errorf("data = %v, want %v", item.GetData(), "data")
	}
}

func TestNewItem_InvalidDuration(t *testing.T) {
	item, err := NewItem("data", 0)
	if err == nil {
		t.Error("expected error for zero duration")
	}
	if item.data != nil {
		t.Error("expected zero-value Item for invalid duration")
	}
}

func TestNewItemPtr_ExpirationWorks(t *testing.T) {
	item, err := NewItemPtr("data", 50*time.Millisecond)
	if err != nil {
		t.Fatalf("NewItemPtr failed: %v", err)
	}

	// Should not be expired immediately
	if item.IsExpired(time.Now()) {
		t.Error("item should not be expired immediately")
	}

	time.Sleep(100 * time.Millisecond)

	// Should be expired after waiting
	if !item.IsExpired(time.Now()) {
		t.Error("item should be expired after TTL")
	}
}
