package wayland

import (
	"sync"
	"sync/atomic"
)

// lifecycle owns connection close and dispatch state. Its mu protects closed
// and beginDispatch; the remaining fields follow the lock order documented on
// conn.
type lifecycle struct {
	mu             sync.Mutex
	closed         bool
	closeMu        sync.Mutex
	dispatchMu     sync.Mutex
	dispatchWG     sync.WaitGroup
	callbackActive atomic.Bool
	// roundtrip is non-nil only while a Roundtrip is active; the goroutine
	// holding dispatchMu owns it.
	roundtrip *roundtripState
}

func (l *lifecycle) isClosed() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.closed
}

// beginDispatch registers an in-flight Dispatch or Roundtrip. The Add happens
// under mu so it cannot race with the close transition: either Close sees the
// dispatch, or beginDispatch sees the closed connection.
func (l *lifecycle) beginDispatch() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return ErrClosed
	}
	l.dispatchWG.Add(1)
	return nil
}

// markClosed returns false when the connection was already closed.
func (l *lifecycle) markClosed() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return false
	}
	l.closed = true
	return true
}
