package wayland

import (
	"syscall"
	"testing"
)

func TestFDQueue(t *testing.T) {
	q := &fdQueue{}
	r1, w1 := pipeFDs(t)
	defer func() { _ = syscall.Close(w1) }()
	q.push([]int{r1})
	if got := q.len(); got != 1 {
		t.Fatalf("len = %d, want 1", got)
	}
	fd, ok := q.take()
	if !ok || fd != r1 {
		t.Fatalf("take = %d, %v; want %d, true", fd, ok, r1)
	}
	_ = syscall.Close(fd)
	if _, ok := q.take(); ok {
		t.Fatal("take on empty queue succeeded")
	}

	queued, queuedW := pipeFDs(t)
	defer func() { _ = syscall.Close(queuedW) }()
	q.push([]int{queued})
	q.close()
	if got := q.len(); got != 0 {
		t.Fatalf("len after close = %d, want 0", got)
	}
	if err := syscall.Fstat(queued, &syscall.Stat_t{}); err == nil {
		t.Fatal("queued descriptor was not closed")
	}

	late, lateW := pipeFDs(t)
	defer func() { _ = syscall.Close(lateW) }()
	q.push([]int{late})
	if got := q.len(); got != 0 {
		t.Fatalf("len after late push = %d, want 0", got)
	}
	if err := syscall.Fstat(late, &syscall.Stat_t{}); err == nil {
		t.Fatal("descriptor pushed after close was not closed")
	}
}
