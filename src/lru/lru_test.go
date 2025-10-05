package lru

import (
	"testing"
	"time"
)

const (
	errExpectedTrueForExisting     = "Expected true for existing key"
	errExpectedBarForExisting      = "Expected 'bar' for existing key"
	errExpectedNonExistForEvicted  = "Expected non-existence for evicted key"
	errExpectedFalseForNonExistent = "Expected false for non-existent key"
	errExpectedFalseForEvicted     = "Expected false for evicted key"
	errExpectedFalseForExpired     = "Expected false for expired key"
	errExpectedNonExistForMissing  = "Expected non-existence for missing key"
	errBasicSetGetFailed           = "Basic set/get operations failed"
	errKeyExpiredTooEarly          = "Key expired too early"
	errKeyShouldHaveExpired        = "Key should have expired"
	errExpectedKeyToBeEvicted      = "Expected key3 to be evicted"
	errExpectedKeyToBePresent      = "Expected key4 to be present"
)

func TestLRUCacheHas(t *testing.T) {
	t.Run("Basic Has functionality", func(t *testing.T) {
		cache := CreateLRUCacheProvider[string](10, 50*time.Second)
		if cache.Has("foo") {
			t.Error(errExpectedFalseForNonExistent)
		}
		cache.Set("foo", "bar")
		if !cache.Has("foo") {
			t.Error(errExpectedTrueForExisting)
		}
	})

	t.Run("Has with eviction", func(t *testing.T) {
		cache := CreateLRUCacheProvider[string](1, 50*time.Second)
		cache.Set("foo", "bar")
		cache.Set("baz", "bar")
		if cache.Has("foo") {
			t.Error(errExpectedFalseForEvicted)
		}
		if !cache.Has("baz") {
			t.Error(errExpectedTrueForExisting)
		}
	})

	t.Run("Has with expiration", func(t *testing.T) {
		cache := CreateLRUCacheProvider[string](1, 500*time.Millisecond)
		cache.Set("foo", "bar")
		if !cache.Has("foo") {
			t.Error(errExpectedTrueForExisting)
		}
		time.Sleep(600 * time.Millisecond)
		if cache.Has("foo") {
			t.Error(errExpectedFalseForExpired)
		}
	})
}

func TestLRUCacheGet(t *testing.T) {
	t.Run("Basic Get functionality", func(t *testing.T) {
		cache := CreateLRUCacheProvider[string](10, 50*time.Second)
		val, exists := cache.Get("foo")
		if exists {
			t.Error(errExpectedNonExistForMissing)
		}
		cache.Set("foo", "bar")
		val, exists = cache.Get("foo")
		if !exists || val != "bar" {
			t.Error(errExpectedBarForExisting)
		}
	})

	t.Run("Get with eviction", func(t *testing.T) {
		cache := CreateLRUCacheProvider[string](1, 50*time.Second)
		cache.Set("foo", "bar")
		cache.Set("baz", "bar")
		_, exists := cache.Get("foo")
		if exists {
			t.Error(errExpectedNonExistForEvicted)
		}
		val, exists := cache.Get("baz")
		if !exists || val != "bar" {
			t.Error(errExpectedBarForExisting)
		}
	})

	t.Run("Get with expiration", func(t *testing.T) {
		cache := CreateLRUCacheProvider[string](1, 500*time.Millisecond)
		cache.Set("foo", "bar")
		val, exists := cache.Get("foo")
		if !exists || val != "bar" {
			t.Error(errExpectedBarForExisting)
		}
		time.Sleep(600 * time.Millisecond)
		_, exists = cache.Get("foo")
		if exists {
			t.Error(errExpectedNonExistForMissing)
		}
	})
}

func TestLRUCacheSetBasic(t *testing.T) {
	cache := CreateLRUCacheProvider[string](2, 50*time.Second)
	cache.Set("foo", "bar")
	val, exists := cache.Get("foo")
	if !exists || val != "bar" {
		t.Error(errExpectedBarForExisting)
	}
}

func TestLRUCacheSetEviction(t *testing.T) {
	cache := CreateLRUCacheProvider[string](2, 50*time.Second)
	cache.Set("foo", "bar")
	cache.Set("baz", "bar")
	cache.Set("bar", "baz")
	_, exists := cache.Get("foo")
	if exists {
		t.Error(errExpectedNonExistForEvicted)
	}
	val, exists := cache.Get("baz")
	if !exists || val != "bar" {
		t.Error(errExpectedBarForExisting)
	}
	val, exists = cache.Get("bar")
	if !exists || val != "baz" {
		t.Error(errExpectedBarForExisting)
	}
}

func TestLRUCacheSetWithLRU(t *testing.T) {
	cache := CreateLRUCacheProvider[string](3, 50*time.Second)
	cache.Set("foo", "bar")
	cache.Set("baz", "bar")
	cache.Set("bar", "baz")
	cache.Get("foo") // Access foo to make it most recently used
	cache.Set("foobar", "barbaz")
	_, exists := cache.Get("baz")
	if exists {
		t.Error(errExpectedNonExistForEvicted)
	}
	val, exists := cache.Get("foo")
	if !exists || val != "bar" {
		t.Error(errExpectedBarForExisting)
	}
}

func TestLRUCacheInitialState(t *testing.T) {
	cache := CreateLRUCacheProvider[string](3, 500*time.Millisecond)
	_, exists := cache.Get("key1")
	if exists {
		t.Error(errExpectedNonExistForMissing)
	}
}

func TestLRUCacheBasicOperations(t *testing.T) {
	cache := CreateLRUCacheProvider[string](3, 500*time.Millisecond)
	cache.Set("key1", "value1")
	cache.Set("key2", "value2")
	val1, exists1 := cache.Get("key1")
	val2, exists2 := cache.Get("key2")
	if !exists1 || val1 != "value1" || !exists2 || val2 != "value2" {
		t.Error(errBasicSetGetFailed)
	}
}

func TestLRUCacheExpiration(t *testing.T) {
	cache := CreateLRUCacheProvider[string](3, 500*time.Millisecond)
	cache.Set("key1", "value1")
	time.Sleep(400 * time.Millisecond)
	if !cache.Has("key1") {
		t.Error(errKeyExpiredTooEarly)
	}
	time.Sleep(200 * time.Millisecond)
	if cache.Has("key1") {
		t.Error(errKeyShouldHaveExpired)
	}
}

func TestLRUCacheEviction(t *testing.T) {
	cache := CreateLRUCacheProvider[string](2, 500*time.Millisecond)
	cache.Set("key3", "value3")
	cache.Set("key4", "value4")
	cache.Set("key5", "value5")

	if cache.Has("key3") {
		t.Error(errExpectedKeyToBeEvicted)
	}
	val4, exists4 := cache.Get("key4")
	if !exists4 || val4 != "value4" {
		t.Error(errExpectedKeyToBePresent)
	}
	val5, exists5 := cache.Get("key5")
	if !exists5 || val5 != "value5" {
		t.Error(errExpectedKeyToBePresent)
	}
}
