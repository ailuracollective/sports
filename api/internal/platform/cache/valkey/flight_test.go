package valkey

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sync/singleflight"
)

func TestFlightGroupRunsOneLoad(t *testing.T) {
	var group singleflight.Group
	var loads atomic.Int32

	start := make(chan struct{})
	var wg sync.WaitGroup
	results := make([]string, 8)
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			value, err, _ := group.Do("key", func() (any, error) {
				loads.Add(1)
				time.Sleep(20 * time.Millisecond)
				return "loaded", nil
			})
			if err != nil {
				t.Errorf("Do() error = %v", err)
				return
			}
			results[i] = value.(string)
		}(i)
	}

	close(start)
	wg.Wait()

	if got := loads.Load(); got != 1 {
		t.Errorf("loads = %d, want 1", got)
	}
	for i, result := range results {
		if result != "loaded" {
			t.Errorf("results[%d] = %q, want %q", i, result, "loaded")
		}
	}
}

func TestFlightGroupSeparatesKeys(t *testing.T) {
	var group singleflight.Group
	first, err, _ := group.Do("first", func() (any, error) { return "a", nil })
	if err != nil {
		t.Fatalf("Do(first) error = %v", err)
	}
	second, err, _ := group.Do("second", func() (any, error) { return "b", nil })
	if err != nil {
		t.Fatalf("Do(second) error = %v", err)
	}
	if first != "a" || second != "b" {
		t.Errorf("Do() = %v, %v; want a, b", first, second)
	}
}

func TestFlightGroupPropagatesError(t *testing.T) {
	var group singleflight.Group
	want := errTestLoad
	_, err, _ := group.Do("key", func() (any, error) { return nil, want })
	if err != want {
		t.Fatalf("Do() error = %v, want %v", err, want)
	}
}

var errTestLoad = errors.New("load failed")
