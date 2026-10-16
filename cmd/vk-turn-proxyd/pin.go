package main

// Pinning: every remote the proxy sends to gets a host route through the
// physical network's gateway before its first packet (proxy.SetDialHook) —
// what VpnService.protect does on Android and fwmark on the router.
//
// On Windows (the app's "all traffic": a 0.0.0.0/0 on the adapter)
// IP_UNICAST_IF was not enough. Measured on a PC (Windows 11 26300, Wi-Fi
// with forwarding on, 2026-10-16): with any route of the tunnel's that is
// better than the physical one — a /32, a /1, even a /0 of lower metric —
// a lookup constrained to the physical interface found nothing, and a socket
// with IP_UNICAST_IF sent into the tunnel anyway. The relays' traffic looped
// through WireGuard at 14 MB/s and broke wintun's ring in two seconds. A /32
// through the gateway is the longest prefix there is: no route of ours beats
// it.

import (
	"log"
	"net/netip"
	"sync"
)

// pinOps is what only the operating system does (pin_windows.go).
type pinOps interface {
	gateway(dev string) (idx int, gw netip.Addr, err error)
	add(idx int, dst, gw netip.Addr) error
	del(idx int, dst, gw netip.Addr) error
}

type pinner struct {
	ops    pinOps
	mu     sync.Mutex
	dev    string
	idx    int
	gw     netip.Addr
	pinned map[netip.Addr]bool
	warned bool
}

func newPinnerWith(ops pinOps, dev string) *pinner {
	p := &pinner{ops: ops, pinned: map[netip.Addr]bool{}}
	p.move(dev)
	return p
}

// hook is proxy.SetDialHook's: "ip:port", already resolved. It never refuses
// a dial — an address it could not pin goes as it went before.
func (p *pinner) hook(_, address string) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return nil
	}
	a := ap.Addr().Unmap()
	// The local networks are on-link (a gateway route would take them off
	// it); the tunnel is IPv4 and so is the gateway.
	if !a.Is4() || a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast() || a.IsUnspecified() || a.IsMulticast() {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.gw.IsValid() {
		return nil
	}
	// Each time, not once per address: Windows deletes an interface's routes
	// with it, and a Wi-Fi that drops and returns between two looks of the
	// app (2 s) brings no "bind" — the pins would be gone unnoticed. The hook
	// runs once per session set up, and an existing route costs one call.
	if err := p.ops.add(p.idx, a, p.gw); err != nil {
		if !p.warned {
			log.Printf("pin: %s via %s: %v — the proxy's traffic may go into the tunnel", a, p.gw, err)
			p.warned = true
		}
		return nil
	}
	p.pinned[a] = true
	return nil
}

// move takes the pins off the old network; the next dial of each address
// pins it on the new one (a network change restarts the sessions anyway).
func (p *pinner) move(dev string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.clearLocked()
	p.dev, p.idx, p.gw = dev, 0, netip.Addr{}
	if dev == "" {
		return
	}
	idx, gw, err := p.ops.gateway(dev)
	if err != nil {
		log.Printf("pin: the gateway of %s: %v — the proxy's addresses are not pinned", dev, err)
		return
	}
	p.idx, p.gw, p.warned = idx, gw, false
	log.Printf("pin: the proxy's addresses through %s on interface %d", gw, idx)
}

func (p *pinner) close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.clearLocked()
}

func (p *pinner) clearLocked() {
	for a := range p.pinned {
		if err := p.ops.del(p.idx, a, p.gw); err != nil {
			log.Printf("pin: removing %s: %v", a, err)
		}
	}
	p.pinned = map[netip.Addr]bool{}
}
