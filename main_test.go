package main

import (
	"fmt"
	"pokedex/pokecache"
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://example.com",
			val: []byte("testdata"),
		},
		{
			key: "https://example.com/path",
			val: []byte("moretestdata"),
		},
	}

	for i, c := range cases {
		t.Run(fmt.Sprintf("Test case %v", i), func(t *testing.T) {
			cache := pokecache.NewCache(interval)
			cache.Add(c.key, c.val)
			val, ok := cache.Get(c.key)
			if !ok {
				t.Errorf("expected to find key")
				return
			}
			if string(val) != string(c.val) {
				t.Errorf("expected to find value")
				return
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := pokecache.NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key")
		return
	}

	time.Sleep(waitTime)

	_, ok = cache.Get("https://example.com")
	if ok {
		t.Errorf("expected to not find key")
		return
	}
}

func TestMap(t *testing.T) {
	const interval = 5 * time.Second

	cache := pokecache.NewCache(interval)
	fakeData := []string{
		"fake_link_1",
		"fake_link_2",
		"fake_link_3",
		"fake_link_4",
		"fake_link_5",
	}

	cache.Add("fake_link_1", []byte("111"))
	cache.Add("fake_link_1", []byte("222"))
	cache.Add("fake_link_1", []byte("333"))
	cache.Add("fake_link_1", []byte("444"))
	cache.Add("fake_link_1", []byte("555"))

	time.Sleep(interval * 2)
	for _, fakeKey := range fakeData {
		if _, ok := cache.Cache[fakeKey]; ok {
			t.Fatalf("%s: SHOULDN'T EXIST ANYMORE", fakeKey)
		}
	}
}
