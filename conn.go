package wayland

import (
	"net"
	"sync"
)

const (
	clientIDMax = 0xFEFFFFFF
	serverIDMin = 0xFF000000
	messageMax  = 65535
)

// conn owns one Wayland connection. Lock order, outer to inner:
//
//	dispatchMu -> writeMu, lifecycle.mu, objectTable.mu, fdQueue.mu, readBuffer.mu
//	writeMu -> lifecycle.mu
//	lifecycle.mu -> objectTable.mu, fdQueue.mu, readBuffer.mu
//	closeMu -> lifecycle.mu, fdQueue.mu
//
// objectTable.mu, fdQueue.mu, and readBuffer.mu are leaves; no path takes
// lifecycle.mu while holding one.
type conn struct {
	objectTable
	lifecycle
	uc      *net.UnixConn
	writeMu sync.Mutex
	rbuf    readBuffer
	fds     fdQueue
}
