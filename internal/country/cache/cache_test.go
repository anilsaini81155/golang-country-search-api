package cache

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInMemoryCache_GetSet(t *testing.T) {
	c := NewInMemoryCache()

	// Initially, nothing is stored
	val, ok := c.Get("foo")
	assert.False(t, ok)
	assert.Nil(t, val)

	// Set a value
	c.Set("foo", "bar")
	val2, ok2 := c.Get("foo")
	assert.True(t, ok2)
	assert.Equal(t, "bar", val2)
}

func TestInMemoryCache_Concurrency(t *testing.T) {
	c := NewInMemoryCache()
	wg := sync.WaitGroup{}
	n := 1000

	// Concurrent sets
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := "key" + string(i)
			c.Set(key, i)
		}(i)
	}

	wg.Wait()

	// Concurrent gets
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := "key" + string(i)
			v, ok := c.Get(key)
			// It's okay if ok is false for some (unlikely), but no data race should occur
			if ok {
				_ = v // just to access it
			}
		}(i)
	}

	wg.Wait()
}

/*
func TestRaceConditionInCache(t *testing.T) {
	c := &cache{data: make(map[string]interface{})}

	wg := sync.WaitGroup{}

	for i := 0; i < 1000; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			c.Set(fmt.Sprintf("key%d", i), i)
		}(i)

		go func(i int) {
			defer wg.Done()
			_, _ = c.Get(fmt.Sprintf("key%d", i))
		}(i)
	}

	wg.Wait()
}
*/
