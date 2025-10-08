package pokecache

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCacheGet(t *testing.T) {
	const interval = 5 * time.Second

	t.Run("Test Key Exist", func(t *testing.T) {
		key := "https://example.com"
		val := []byte("testdata")

		cache := NewCache(interval)
		cache.Add(key, val)

		v, ok := cache.Get(key)

		assert.Equal(t, val, v)
		assert.True(t, ok)
	})
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	_, ok := cache.Get("https://example.com")
	assert.True(t, ok, "Key must exist")

	time.Sleep(waitTime)

	_, ok = cache.Get("https://example.com")

	assert.False(t, ok, "Expect cleared cache")
}

func TestCacheList(t *testing.T) {
	const interval = 5 * time.Millisecond
	cache := NewCache(interval)
	cache.Add("https://example.com", []byte("testdata"))
	cache.Add("https://example2.com", []byte("testdata2"))
	cache.Add("https://example3.com", []byte("testdata3"))

	_, ok := cache.Get("https://example.com")
	assert.True(t, ok, "Key must exist")

	_, ok = cache.Get("https://example2.com")
	assert.True(t, ok, "Key must exist")

	_, ok = cache.Get("https://example3.com")
	assert.True(t, ok, "Key must exist")

	cacheData := cache.List()
	cacheDataPart := map[string][]byte{}
	for k, v := range cacheData {
		cacheDataPart[k] = v.val
	}

	assert.Equal(t, map[string][]byte{
		"https://example.com":  []byte("testdata"),
		"https://example2.com": []byte("testdata2"),
		"https://example3.com": []byte("testdata3"),
	}, cacheDataPart)
}
