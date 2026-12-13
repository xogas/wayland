package wayland

import (
	"encoding/binary"
	"sync"
)

// readBuffer holds unframed bytes read from the socket. Its mutex is a leaf:
// no path takes lifecycle.mu while holding it.
type readBuffer struct {
	mu  sync.Mutex
	buf []byte
}

func (b *readBuffer) len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.buf)
}

func (b *readBuffer) append(data []byte) {
	b.mu.Lock()
	b.buf = append(b.buf, data...)
	b.mu.Unlock()
}

func (b *readBuffer) header() (objectID uint32, size int, opcode uint16, ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.buf) < 8 {
		return 0, 0, 0, false
	}
	objectID = binary.LittleEndian.Uint32(b.buf[0:4])
	word := binary.LittleEndian.Uint32(b.buf[4:8])
	return objectID, int(word >> 16), uint16(word), true
}

func (b *readBuffer) take(size int) ([]byte, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if size < 8 || size > len(b.buf) {
		return nil, false
	}
	body := append([]byte(nil), b.buf[8:size]...)
	b.buf = b.buf[size:]
	return body, true
}

func (b *readBuffer) unread(frame []byte) {
	b.mu.Lock()
	b.buf = append(frame, b.buf...)
	b.mu.Unlock()
}
