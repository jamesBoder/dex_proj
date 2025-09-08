// go
package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	cache := NewCache(5 * time.Second)
	key := "https://example.com"
	val := []byte("testdata")

	cache.Add(key, val)
	got, ok := cache.Get(key)
	if !ok || string(got) != string(val) {
		t.Fatalf("cache get failed")
	}
}

func TestReapLoop(t *testing.T) {
	interval := 5 * time.Millisecond
	cache := NewCache(interval)
	cache.Add("k", []byte("v"))

	if _, ok := cache.Get("k"); !ok {
		t.Fatalf("expected key present initially")
	}

	time.Sleep(interval + 5*time.Millisecond)

	if _, ok := cache.Get("k"); ok {
		t.Fatalf("expected key to be reaped")
	}
}
