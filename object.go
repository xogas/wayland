package wayland

import (
	"fmt"
	"sync"
)

// objectTable owns the object map, the client ID allocator, and the mutable
// state of every Proxy. Its mutex is taken after lifecycle.mu in newObject,
// newIncomingObject, and sendRequest; no path takes lifecycle.mu while holding
// it.
type objectTable struct {
	mu      sync.Mutex
	owner   *conn
	objects map[uint32]*Proxy
	nextID  uint32
	free    []uint32
}

func (t *objectTable) initTable(owner *conn) {
	t.owner = owner
	t.objects = make(map[uint32]*Proxy)
	t.nextID = 2
}

func (t *objectTable) lookup(id uint32) *Proxy {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.objects[id]
}

func (c *conn) newObject(iface *Interface, version uint32, serverOwned bool) (*Proxy, error) {
	c.lifecycle.mu.Lock()
	defer c.lifecycle.mu.Unlock()
	if c.closed {
		return nil, ErrClosed
	}
	return c.insert(iface, version, serverOwned)
}

func (t *objectTable) insert(iface *Interface, version uint32, serverOwned bool) (*Proxy, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if iface == nil {
		return nil, fmt.Errorf("new object: nil interface: %w", ErrInvalidArgument)
	}
	if version < 1 || version > iface.Version {
		return nil, fmt.Errorf("new %s v%d: %w", iface.Name, version, ErrVersion)
	}
	id, err := t.allocIDLocked()
	if err != nil {
		return nil, fmt.Errorf("new %s v%d: %w", iface.Name, version, err)
	}
	p := &Proxy{
		conn:        t.owner,
		id:          id,
		version:     version,
		iface:       iface,
		state:       stateAlive,
		serverOwned: serverOwned,
	}
	t.objects[id] = p
	return p, nil
}

func (c *conn) newIncomingObject(iface *Interface, version uint32, id uint32) (*Proxy, error) {
	c.lifecycle.mu.Lock()
	defer c.lifecycle.mu.Unlock()
	if c.closed {
		return nil, ErrClosed
	}
	return c.insertIncoming(iface, version, id)
}

func (t *objectTable) insertIncoming(iface *Interface, version uint32, id uint32) (*Proxy, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if iface == nil || id == 0 || version < 1 || version > iface.Version {
		return nil, fmt.Errorf("incoming %v id %d v%d: %w", iface, id, version, ErrProtocolViolation)
	}
	if _, exists := t.objects[id]; exists {
		return nil, fmt.Errorf("incoming object %d: %w", id, ErrProtocolViolation)
	}
	p := &Proxy{
		conn:        t.owner,
		id:          id,
		version:     version,
		iface:       iface,
		state:       stateAlive,
		serverOwned: true,
	}
	t.objects[id] = p
	return p, nil
}

func (t *objectTable) allocIDLocked() (uint32, error) {
	for n := len(t.free); n > 0; n = len(t.free) {
		id := t.free[n-1]
		t.free = t.free[:n-1]
		if id >= 1 && id <= clientIDMax {
			return id, nil
		}
	}
	// ID 0 is never an object and ID 1 is reserved for wl_display.
	if t.nextID < 2 {
		t.nextID = 2
	}
	if t.nextID > clientIDMax {
		return 0, ErrIDExhausted
	}
	id := t.nextID
	t.nextID++
	return id, nil
}

func (t *objectTable) release(p *Proxy) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if p == nil || p.conn != t.owner {
		return fmt.Errorf("release: %w", ErrInvalidArgument)
	}
	if p.serverOwned {
		return fmt.Errorf("release %d: server-owned: %w", p.id, ErrInvalidOperation)
	}
	if p.sending != 0 {
		return fmt.Errorf("release %d: send in flight: %w", p.id, ErrInvalidOperation)
	}
	if p.sent {
		return fmt.Errorf("release %d: %w", p.id, ErrInvalidOperation)
	}
	if p.state == stateDestroyed {
		return nil
	}
	delete(t.objects, p.id)
	if p.id >= 1 && p.id <= clientIDMax {
		t.free = append(t.free, p.id)
	}
	p.state = stateDestroyed
	return nil
}

// deleteID handles wl_display.delete_id. A live client-owned object may not be
// deleted: only destroyPending objects and server-owned objects (for example a
// wl_callback that received done) are eligible.
func (t *objectTable) deleteID(id uint32) error {
	t.mu.Lock()
	p, ok := t.objects[id]
	if !ok {
		t.mu.Unlock()
		// Unknown server-range children belong to an interface this client has
		// no signature for; delete_id for them is safe to ignore. Unknown
		// client-range IDs remain protocol errors.
		if id >= serverIDMin {
			return nil
		}
		return fmt.Errorf("delete_id %d: %w", id, ErrProtocolViolation)
	}
	if !p.serverOwned && p.state != stateDestroyPending {
		name := p.iface.Name
		t.mu.Unlock()
		return fmt.Errorf("delete_id %d for live %s: %w", id, name, ErrProtocolViolation)
	}
	delete(t.objects, id)
	p.state = stateDestroyed
	if id >= 1 && id <= clientIDMax {
		t.free = append(t.free, id)
	}
	t.mu.Unlock()
	return nil
}

func (t *objectTable) markTombstone(p *Proxy) {
	if p == nil {
		return
	}
	t.mu.Lock()
	if t.objects[p.id] == p {
		p.tombstone = true
	}
	t.mu.Unlock()
}

func (t *objectTable) markDestroyPending(p *Proxy) {
	if p == nil {
		return
	}
	t.mu.Lock()
	if t.objects[p.id] == p && p.state == stateAlive {
		p.state = stateDestroyPending
	}
	t.mu.Unlock()
}
