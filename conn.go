package wayland

import (
	"net"
	"sync"
	"sync/atomic"
)

const (
	clientIDMax = 0xFEFFFFFF
	serverIDMin = 0xFF000000
	messageMax  = 65535
)

// conn owns one Wayland connection. Lock order, outer to inner:
//
//	dispatchMu -> writeMu, conn.mu, objectTable.mu, fdQueue.mu, readBuffer.mu
//	writeMu -> conn.mu
//	conn.mu -> objectTable.mu, fdQueue.mu, readBuffer.mu
//	closeMu -> conn.mu, fdQueue.mu
//
// objectTable.mu, fdQueue.mu, and readBuffer.mu are leaves; no path takes
// conn.mu while holding one.
type conn struct {
	objectTable
	uc             *net.UnixConn
	mu             sync.Mutex
	writeMu        sync.Mutex
	dispatchMu     sync.Mutex
	closeMu        sync.Mutex
	dispatchWG     sync.WaitGroup
	callbackActive atomic.Bool
	closed         bool
	rbuf           readBuffer
	fds            fdQueue
	// roundtrip is non-nil only while a Roundtrip is active. The goroutine
	// that holds dispatchMu reads and writes it.
	roundtrip *roundtripState
}

func (c *conn) isClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

// beginDispatch registers an in-flight Dispatch/Roundtrip. It is paired with
// dispatchWG.Done by the caller; Close waits on the same WaitGroup after
// closing the socket. The Add happens under c.mu so it cannot race with the
// close transition: either the Close sees the dispatch, or beginDispatch sees
// the closed connection.
func (c *conn) beginDispatch() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return ErrClosed
	}
	c.dispatchWG.Add(1)
	return nil
}
