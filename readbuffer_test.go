package wayland

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestReadBuffer(t *testing.T) {
	var b readBuffer
	frame := make([]byte, 12)
	binary.LittleEndian.PutUint32(frame[0:4], 7)
	binary.LittleEndian.PutUint32(frame[4:8], uint32(12)<<16|3)
	copy(frame[8:], []byte{1, 2, 3, 4})

	b.append(frame[:4])
	if _, _, _, ok := b.header(); ok {
		t.Fatal("header succeeded on a partial frame")
	}
	if _, ok := b.take(12); ok {
		t.Fatal("take succeeded on a partial frame")
	}
	b.append(frame[4:])
	if got := b.len(); got != len(frame) {
		t.Fatalf("len = %d, want %d", got, len(frame))
	}
	objectID, size, opcode, ok := b.header()
	if !ok || objectID != 7 || size != 12 || opcode != 3 {
		t.Fatalf("header = %d, %d, %d, %v", objectID, size, opcode, ok)
	}
	body, ok := b.take(size)
	if !ok || !bytes.Equal(body, []byte{1, 2, 3, 4}) {
		t.Fatalf("take = % x, %v", body, ok)
	}
	if b.len() != 0 {
		t.Fatalf("len after take = %d, want 0", b.len())
	}

	b.unread(frame)
	objectID, size, opcode, ok = b.header()
	if !ok || objectID != 7 || size != 12 || opcode != 3 {
		t.Fatalf("header after unread = %d, %d, %d, %v", objectID, size, opcode, ok)
	}
}
