// Package wayland is a pure Go client for the Wayland protocol on linux/amd64.
// It targets the protocol, not a specific compositor.
//
// It uses only the standard library: no CGO, no libwayland, no
// wayland-scanner. Connect or Dial opens a Display; Proxy values represent
// protocol objects, Send encodes requests, and Dispatch and Roundtrip deliver
// events to EventSink values.
//
// Core wl_* interfaces live in this package. Extension protocols are generated
// into subpackages of protocols/; bind an advertised global with the generated
// helpers or Registry.Bind.
package wayland
