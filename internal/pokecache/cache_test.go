package pokecache

import (
	"testing"
	"bytes"
	"time"
)	


func TestCacheAddGet(t *testing.T) {
	cases := []struct {
		key      string
		value    []byte
		expected []byte
	}{
		{
			key:  "chicken",
			value:  []byte("chicken"),
			expected: []byte("chicken"),
		},
		{
			key:  "hello world",
			value:  []byte("hello world"),
			expected: []byte("hello world"),
		},
		{
			key:  "hello world",
			value:  []byte("poop"),
			expected: []byte("poop"),
		},
		{
			key:  "chicken",
			value:  []byte("watermelon"),
			expected: []byte("watermelon"),
		},
		// add more cases here	
	} 
	interval := time.Hour
	cache := NewCache(interval)
	for _, c := range cases {
		cache.Add(c.key, c.value)
		retrieve, found := cache.Get(c.key)
		if !found {
			t.Fatalf("key-value pair doesn't exist")
		}
		if !bytes.Equal(retrieve, c.expected) {
			t.Fatalf("value of cache entry: %v and value of expected cache entry: %v don't match", retrieve, c.expected)
		}
		// Check each key value pair in the map
		// if they don't match, use t.Errorf to print an error message
		// and fail the test
		
	}	
}

func TestCacheGetMissing(t *testing.T) {
	cases := []struct {
		key      string
		expected bool
	}{
		{
			key:  "",
			expected: false,
		},
		{
			key:  " ",
			expected: false,
		},
		// add more cases here	
	} 
	interval := time.Hour
	cache := NewCache(interval)
	for _, c := range cases {
		_, found := cache.Get(c.key)
		if found != c.expected {
			t.Fatalf("Expected failure test doesn't fail")
		}
		
	}
}


func TestCleanUp(t *testing.T) {
	cases := []struct {
		interval time.Duration
		key 	 string
		value 	[]byte
		expected bool
	} {
		{
			interval: 5 * time.Millisecond,
			key: "chigga",
			value: []byte("chigga"),
			expected: false,
		},	
	}	
	
	for _, c := range cases {
		cache := NewCache(c.interval)
		cache.Add(c.key, c.value)
		time.Sleep(6 * time.Millisecond)
		retrieve, found := cache.Get(c.key)
		if found != c.expected {
			t.Fatalf("Clean up didn't work as intended (the key still exists)")
		}
		if bytes.Equal(retrieve, c.value) {
			t.Fatalf("Clean up didn't work as intended (the value still exists)")
		}
	}
}
