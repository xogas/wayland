package wayland

import (
	"errors"
	"testing"
)

func TestLifecycle(t *testing.T) {
	var l lifecycle
	if l.isClosed() {
		t.Fatal("new lifecycle is closed")
	}
	if err := l.beginDispatch(); err != nil {
		t.Fatalf("beginDispatch: %v", err)
	}
	l.dispatchWG.Done()
	if !l.markClosed() {
		t.Fatal("first markClosed returned false")
	}
	if l.markClosed() {
		t.Fatal("second markClosed returned true")
	}
	if !l.isClosed() {
		t.Fatal("lifecycle not closed after markClosed")
	}
	if err := l.beginDispatch(); !errors.Is(err, ErrClosed) {
		t.Fatalf("beginDispatch after close = %v, want ErrClosed", err)
	}
}
