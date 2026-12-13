package wayland

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func errorTestDisplay(t *testing.T) (*Display, *net.UnixConn) {
	t.Helper()
	a, b := unixPair(t)
	d := newDisplay(a)
	t.Cleanup(func() {
		_ = d.Close()
		_ = b.Close()
	})
	return d, b
}

func TestProtocolError(t *testing.T) {
	d, b := errorTestDisplay(t)
	iface := testInterface("test_error", 1, nil,
		[]Message{{Name: "e", Since: 1, Args: []ArgSpec{{Name: "n", Type: ArgUint}}}})
	var calls int
	p := newTestProxy(t, d, iface, 1, funcSink{fn: func(uint16, []Arg) error {
		calls++
		return nil
	}})

	writeFrame(t, b, p.ID(), 0, appendU32(nil, 7))
	if err := d.Dispatch(); err != nil {
		t.Fatalf("normal dispatch: %v", err)
	}
	if calls != 1 {
		t.Fatalf("callbacks = %d, want 1", calls)
	}

	msg := "bad request"
	spec := mustInterface("wl_display").Events[0]
	data, _, err := encodeRequest(d.p, 0, spec, []Arg{Object(p.ID()), Uint(5), String(&msg)})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	writeFrame(t, b, 1, 0, data[8:])

	err = d.Dispatch()
	var pe *ProtocolError
	if !errors.As(err, &pe) {
		t.Fatalf("dispatch = %v, want *ProtocolError", err)
	}
	if pe.ObjectID != p.ID() || pe.Interface != iface.Name || pe.Code != 5 || pe.Message != msg {
		t.Fatalf("protocol error = %+v", pe)
	}
	if !errors.Is(err, ErrProtocolViolation) {
		t.Fatal("ProtocolError does not match ErrProtocolViolation")
	}
	if !strings.Contains(err.Error(), iface.Name) || !strings.Contains(err.Error(), msg) {
		t.Fatalf("protocol error message lacks fields: %v", err)
	}
	if !d.p.conn.isClosed() {
		t.Fatal("connection not closed after protocol error")
	}
	if calls != 1 {
		t.Fatalf("callbacks after error = %d, want 1", calls)
	}
	if err := d.Dispatch(); !errors.Is(err, ErrClosed) {
		t.Fatalf("subsequent dispatch = %v, want ErrClosed", err)
	}
}

func TestProtocolErrorZeroObject(t *testing.T) {
	d, b := errorTestDisplay(t)
	msg := "global failure"
	body := appendU32(nil, 0)
	body = appendU32(body, 9)
	body = appendU32(body, uint32(len(msg)+1))
	body = append(body, msg...)
	body = append(body, 0)
	body = pad4(body)
	writeFrame(t, b, 1, 0, body)

	err := d.Dispatch()
	var pe *ProtocolError
	if !errors.As(err, &pe) {
		t.Fatalf("dispatch = %v, want *ProtocolError", err)
	}
	if pe.ObjectID != 0 || pe.Interface != "" || pe.Code != 9 || pe.Message != msg {
		t.Fatalf("protocol error = %+v", pe)
	}
	if !errors.Is(err, ErrProtocolViolation) {
		t.Fatal("ProtocolError does not match ErrProtocolViolation")
	}
	if !d.p.conn.isClosed() {
		t.Fatal("connection not closed after protocol error")
	}
}

func TestIOError(t *testing.T) {
	t.Run("dispatch_eof", func(t *testing.T) {
		d, b := errorTestDisplay(t)
		_ = b.Close()
		err := d.Dispatch()
		if !errors.Is(err, ErrIO) || !errors.Is(err, io.EOF) {
			t.Fatalf("dispatch = %v, want ErrIO and io.EOF", err)
		}
		if !d.p.conn.isClosed() {
			t.Fatal("connection not closed after EOF")
		}
	})

	t.Run("send_eof", func(t *testing.T) {
		d, b := errorTestDisplay(t)
		iface := testInterface("test_io", 1, []Message{{Name: "ping", Since: 1}}, nil)
		p := newTestProxy(t, d, iface, 1, nil)
		_ = b.Close()
		var err error
		for range 100 {
			if err = p.Send(0); err != nil {
				break
			}
			time.Sleep(time.Millisecond)
		}
		if !errors.Is(err, ErrIO) {
			t.Fatalf("send after peer close = %v, want ErrIO", err)
		}
	})

	t.Run("mid_frame_eof", func(t *testing.T) {
		d, b := errorTestDisplay(t)
		writeRawHeader(t, b, 1, 0, 16)
		if _, err := b.Write([]byte{0, 0, 0, 0}); err != nil {
			t.Fatalf("write partial body: %v", err)
		}
		_ = b.Close()
		err := d.Dispatch()
		if !errors.Is(err, ErrIO) {
			t.Fatalf("dispatch = %v, want ErrIO", err)
		}
		if !d.p.conn.isClosed() {
			t.Fatal("connection not closed after mid-frame EOF")
		}
	})
}

func TestErrorChain(t *testing.T) {
	t.Run("dial", func(t *testing.T) {
		_, err := DialContext(context.Background(), filepath.Join(t.TempDir(), "missing.sock"))
		if !errors.Is(err, ErrConnect) || !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("DialContext = %v, want ErrConnect and fs.ErrNotExist", err)
		}
		if errors.Is(err, ErrSource) {
			t.Fatalf("DialContext = %v, must not match ErrSource", err)
		}
		if !strings.Contains(err.Error(), "dial") {
			t.Fatalf("error lacks operation context: %v", err)
		}
	})

	t.Run("write", func(t *testing.T) {
		d, b := errorTestDisplay(t)
		_ = b.Close()
		err := d.p.conn.write([]byte{0, 0, 0, 0}, nil)
		if !errors.Is(err, ErrIO) || !errors.Is(err, syscall.EPIPE) {
			t.Fatalf("write = %v, want ErrIO and EPIPE", err)
		}
	})

	t.Run("sink", func(t *testing.T) {
		d, b := errorTestDisplay(t)
		sinkErr := errors.New("sink failed")
		iface := testInterface("test_sink", 1, nil,
			[]Message{{Name: "e", Since: 1, Args: []ArgSpec{{Name: "n", Type: ArgUint}}}})
		p := newTestProxy(t, d, iface, 1, funcSink{fn: func(uint16, []Arg) error {
			return sinkErr
		}})
		writeFrame(t, b, p.ID(), 0, appendU32(nil, 1))
		err := d.Dispatch()
		if !errors.Is(err, ErrProtocolViolation) || !errors.Is(err, sinkErr) {
			t.Fatalf("dispatch = %v, want ErrProtocolViolation and sink error", err)
		}
		if !d.p.conn.isClosed() {
			t.Fatal("connection not closed after sink error")
		}
	})
}
