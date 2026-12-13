package wayland

import "fmt"

// EventSink receives decoded events.
//
// DispatchEvent runs on the goroutine that called Dispatch or Roundtrip. The
// args are valid only for the call; fd arguments become the sink's
// responsibility. A non-nil return closes the connection and is reported as
// ErrProtocolViolation. Callbacks must not call Dispatch or Roundtrip.
type EventSink interface {
	DispatchEvent(opcode uint16, args []Arg) error
}

// Global is one wl_registry.global; Version is the advertised maximum.
type Global struct {
	Name      uint32
	Interface string
	Version   uint32
}

type objectState uint8

const (
	stateAlive objectState = iota
	stateDestroyPending
	stateDestroyed
)

// Proxy is a runtime object handle.
type Proxy struct {
	conn        *conn
	id          uint32
	version     uint32
	iface       *Interface
	sink        EventSink
	state       objectState
	serverOwned bool
	sent        bool
	// sending counts in-flight Send calls; Release is rejected while non-zero.
	sending int
	// tombstone marks a canceled Roundtrip callback. Its events are consumed
	// and discarded until the server sends delete_id.
	tombstone bool
}

// ID returns the wire object id; it is never 0 for a live object.
func (p *Proxy) ID() uint32 { return p.id }

// Version returns the negotiated interface version.
func (p *Proxy) Version() uint32 { return p.version }

// Interface returns the object metadata.
func (p *Proxy) Interface() *Interface { return p.iface }

// SetSink installs the event sink; a second call returns ErrInvalidOperation.
func (p *Proxy) SetSink(sink EventSink) error {
	if sink == nil {
		return fmt.Errorf("set sink: %w", ErrInvalidArgument)
	}
	if p == nil || p.conn == nil {
		return fmt.Errorf("set sink: %w", ErrInvalidArgument)
	}
	p.conn.objectTable.mu.Lock()
	defer p.conn.objectTable.mu.Unlock()
	if p.state != stateAlive || p.tombstone {
		return fmt.Errorf("set sink: %w", ErrObjectDestroyed)
	}
	if p.sink != nil {
		return fmt.Errorf("set sink: %w", ErrInvalidOperation)
	}
	p.sink = sink
	return nil
}

// Send encodes and writes one request; it is safe for concurrent use.
func (p *Proxy) Send(opcode uint16, args ...Arg) error {
	if p == nil || p.conn == nil {
		return fmt.Errorf("send: %w", ErrInvalidArgument)
	}
	return p.conn.sendRequest(p, opcode, args)
}

// NewObject allocates a child object at min(parent version, interface version).
func (p *Proxy) NewObject(iface *Interface) (*Proxy, error) {
	if p == nil || p.conn == nil {
		return nil, fmt.Errorf("new object: %w", ErrInvalidArgument)
	}
	if iface == nil {
		return nil, fmt.Errorf("new object: nil interface: %w", ErrInvalidArgument)
	}
	version := min(iface.Version, p.version)
	return p.newObjectWithVersion(iface, version)
}

func (p *Proxy) newObjectWithVersion(iface *Interface, version uint32) (*Proxy, error) {
	if p == nil || p.conn == nil || iface == nil {
		return nil, fmt.Errorf("new object: %w", ErrInvalidArgument)
	}
	p.conn.objectTable.mu.Lock()
	alive := p.state == stateAlive && !p.tombstone
	p.conn.objectTable.mu.Unlock()
	if !alive {
		return nil, fmt.Errorf("new %s: %w", iface.Name, ErrObjectDestroyed)
	}
	if version < 1 || version > iface.Version {
		return nil, fmt.Errorf("new %s v%d: %w", iface.Name, version, ErrVersion)
	}
	return p.conn.newObject(iface, version, false)
}

func (p *Proxy) markServerOwned() {
	if p == nil || p.conn == nil {
		return
	}
	p.conn.objectTable.mu.Lock()
	p.serverOwned = true
	p.conn.objectTable.mu.Unlock()
}

// Release frees an unsent client object that has no send in flight. It must not
// run concurrently with NewObject or SetSink.
func (p *Proxy) Release() error {
	if p == nil || p.conn == nil {
		return fmt.Errorf("release: %w", ErrInvalidArgument)
	}
	return p.conn.release(p)
}
