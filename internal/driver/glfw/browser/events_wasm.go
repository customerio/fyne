//go:build wasm

package browser

import "sync"

// eventQueue runs input events one at a time on a single goroutine, in the
// order the DOM fired them, so a key's text can never be overtaken by the next
// key while the callbacks wait on the app's main loop.
type eventQueue struct {
	mu     sync.Mutex
	events []func()
	closed bool
	wake   chan struct{}
}

func newEventQueue() *eventQueue {
	q := &eventQueue{wake: make(chan struct{}, 1)}
	go q.run()
	return q
}

// push never blocks, because it is called from JS event handlers.
func (q *eventQueue) push(event func()) {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return
	}
	q.events = append(q.events, event)
	q.mu.Unlock()
	q.signal()
}

func (q *eventQueue) close() {
	q.mu.Lock()
	q.closed = true
	q.mu.Unlock()
	q.signal()
}

func (q *eventQueue) signal() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

func (q *eventQueue) run() {
	for range q.wake {
		for {
			event, ok, closed := q.next()
			if closed {
				return
			}
			if !ok {
				break
			}
			event()
		}
	}
}

func (q *eventQueue) next() (event func(), ok, closed bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return nil, false, true
	}
	if len(q.events) == 0 {
		return nil, false, false
	}
	event = q.events[0]
	q.events[0] = nil
	q.events = q.events[1:]
	return event, true, false
}
