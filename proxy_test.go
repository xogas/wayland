package wayland

import (
	"context"
	"errors"
	"testing"
)

func TestProxyInvalidUse(t *testing.T) {
	var p *Proxy
	if err := p.Send(0); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("nil Send = %v, want ErrInvalidArgument", err)
	}
	if err := p.SetSink(funcSink{}); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("nil SetSink = %v, want ErrInvalidArgument", err)
	}
	if _, err := p.NewObject(nil); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("nil NewObject = %v, want ErrInvalidArgument", err)
	}
	if err := p.Release(); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("nil Release = %v, want ErrInvalidArgument", err)
	}
}

func TestProxyDestroyed(t *testing.T) {
	c := newTestConn()
	p, err := c.newObject(mustInterface("wl_registry"), 1, false)
	if err != nil {
		t.Fatalf("new object: %v", err)
	}
	if _, err := p.NewObject(nil); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("nil iface NewObject = %v, want ErrInvalidArgument", err)
	}
	if err := c.release(p); err != nil {
		t.Fatalf("release: %v", err)
	}
	if err := p.Send(0); !errors.Is(err, ErrObjectDestroyed) {
		t.Fatalf("destroyed Send = %v, want ErrObjectDestroyed", err)
	}
	if err := p.SetSink(funcSink{}); !errors.Is(err, ErrObjectDestroyed) {
		t.Fatalf("destroyed SetSink = %v, want ErrObjectDestroyed", err)
	}
	if _, err := p.NewObject(mustInterface("wl_registry")); !errors.Is(err, ErrObjectDestroyed) {
		t.Fatalf("destroyed NewObject = %v, want ErrObjectDestroyed", err)
	}
	if err := p.Release(); err != nil {
		t.Fatalf("repeat release = %v, want nil", err)
	}
}

func TestProxyReleaseGuards(t *testing.T) {
	c := newTestConn()
	incoming, err := c.newIncomingObject(mustInterface("wl_callback"), 1, 0xFF000001)
	if err != nil {
		t.Fatalf("incoming object: %v", err)
	}
	if err := incoming.Release(); !errors.Is(err, ErrInvalidOperation) {
		t.Fatalf("server-owned Release = %v, want ErrInvalidOperation", err)
	}

	p, err := c.newObject(mustInterface("wl_registry"), 1, false)
	if err != nil {
		t.Fatalf("new object: %v", err)
	}
	c.objectTable.mu.Lock()
	p.sending = 1
	c.objectTable.mu.Unlock()
	if err := p.Release(); !errors.Is(err, ErrInvalidOperation) {
		t.Fatalf("Release during send = %v, want ErrInvalidOperation", err)
	}
	c.objectTable.mu.Lock()
	p.sending = 0
	c.objectTable.mu.Unlock()
	if err := p.Release(); err != nil {
		t.Fatalf("Release after send: %v", err)
	}
}

func TestDialContextNil(t *testing.T) {
	var ctx context.Context
	//nolint:staticcheck // a nil context is the input under test
	if _, err := DialContext(ctx, "wayland-0"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("DialContext(nil) = %v, want ErrInvalidArgument", err)
	}
}
