//go:build !windows

package main

// The router (fwmark) and the Android app (protect) keep the proxy's sockets
// off the tunnel by other means: nothing to pin.
func newPinner(string) *pinner { return nil }
