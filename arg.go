package wayland

import "math"

// Arg is one wire argument. The constructor sets the type; accessors return
// the value for that type. String preserves null vs empty; Array cannot
// (zero length decodes as nil); Object and NewID use 0 for null.
type Arg struct {
	typ   ArgType
	i32   int32
	u32   uint32
	f64   float64
	str   *string
	bytes []byte
	fd    int
	proxy *Proxy
}

// Int returns a signed 32-bit int argument.
func Int(v int32) Arg { return Arg{typ: ArgInt, i32: v} }

// Uint returns an unsigned 32-bit int argument.
func Uint(v uint32) Arg { return Arg{typ: ArgUint, u32: v} }

// Fixed returns a 24.8 fixed-point argument.
func Fixed(v float64) Arg { return Arg{typ: ArgFixed, f64: v} }

// String returns a string argument; nil is null.
func String(v *string) Arg { return Arg{typ: ArgString, str: v} }

// Array returns an array argument; nil is null.
func Array(v []byte) Arg { return Arg{typ: ArgArray, bytes: v} }

// FD returns a file-descriptor argument. The caller keeps ownership; the
// descriptor must be open when the request is encoded.
func FD(v int) Arg { return Arg{typ: ArgFD, fd: v} }

// NewID returns a new_id argument; 0 is null when the argument allows it.
func NewID(id uint32) Arg { return Arg{typ: ArgNewID, u32: id} }

// Object returns an object argument; 0 is null.
func Object(id uint32) Arg { return Arg{typ: ArgObject, u32: id} }

// Int returns the signed 32-bit value.
func (a Arg) Int() int32 { return a.i32 }

// Uint returns the unsigned 32-bit value.
func (a Arg) Uint() uint32 { return a.u32 }

// Fixed returns the 24.8 fixed-point value as float64.
func (a Arg) Fixed() float64 { return a.f64 }

// String returns the string; null is empty.
func (a Arg) String() string {
	if a.str == nil {
		return ""
	}
	return *a.str
}

// StringPtr returns the string, or nil for null.
func (a Arg) StringPtr() *string { return a.str }

// Array returns the array bytes; nil covers null and empty.
func (a Arg) Array() []byte { return a.bytes }

// FD returns the file descriptor; ownership stays with the caller.
func (a Arg) FD() int { return a.fd }

// Proxy returns the referenced object, or nil for null.
func (a Arg) Proxy() *Proxy { return a.proxy }

// ID returns the wire object id; 0 is null.
func (a Arg) ID() uint32 { return a.u32 }

func (a Arg) fixedRaw() int32 {
	return int32(math.Round(a.f64 * 256))
}
