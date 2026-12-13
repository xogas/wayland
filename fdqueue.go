package wayland

import "sync"

// fdQueue holds received file descriptors until decodeArgs consumes them.
// A push after close closes the descriptors instead of queueing them.
type fdQueue struct {
	mu     sync.Mutex
	fds    []int
	closed bool
}

func (q *fdQueue) push(fds []int) {
	if len(fds) == 0 {
		return
	}
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		closeFDs(fds)
		return
	}
	q.fds = append(q.fds, fds...)
	q.mu.Unlock()
}

func (q *fdQueue) take() (int, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.fds) == 0 {
		return 0, false
	}
	fd := q.fds[0]
	q.fds = q.fds[1:]
	return fd, true
}

func (q *fdQueue) len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.fds)
}

// close marks the queue closed and closes every queued descriptor.
func (q *fdQueue) close() {
	q.mu.Lock()
	q.closed = true
	fds := q.fds
	q.fds = nil
	q.mu.Unlock()
	closeFDs(fds)
}
