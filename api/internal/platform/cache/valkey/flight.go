package valkey

import "sync"

// flightGroup deduplicates concurrent loads for the same key. It is the small
// subset of singleflight the cache needs: one leader runs fn, waiters block and
// receive the same result. The group keeps no reference after a call finishes.
type flightGroup struct {
	mu    sync.Mutex
	calls map[string]*flightCall
}

type flightCall struct {
	done  chan struct{}
	value any
	err   error
}

// Do runs fn once for key while another call for the same key is in flight.
func (g *flightGroup) Do(key string, fn func() (any, error)) (any, error) {
	g.mu.Lock()
	if call, ok := g.calls[key]; ok {
		g.mu.Unlock()
		<-call.done
		return call.value, call.err
	}
	if g.calls == nil {
		g.calls = make(map[string]*flightCall)
	}
	call := &flightCall{done: make(chan struct{})}
	g.calls[key] = call
	g.mu.Unlock()

	defer func() {
		// Delete and close while holding the lock so a caller that arrives after
		// the delete always starts a fresh call instead of finding a closing one.
		g.mu.Lock()
		delete(g.calls, key)
		close(call.done)
		g.mu.Unlock()
	}()

	call.value, call.err = fn()
	return call.value, call.err
}
