package main

import (
	"errors"
	"net/netip"
	"sort"
	"strings"
	"testing"
)

type fakePins struct {
	gws    map[string]netip.Addr
	routes map[string]bool // "idx dst via gw"
	fail   bool
}

func (f *fakePins) gateway(dev string) (int, netip.Addr, error) {
	gw, ok := f.gws[dev]
	if !ok {
		return 0, netip.Addr{}, errors.New("no gateway")
	}
	return len(dev), gw, nil // "17" → 2: any index the test can tell apart
}

func (f *fakePins) add(idx int, dst, gw netip.Addr) error {
	if f.fail {
		return errors.New("access denied")
	}
	f.routes[key(idx, dst, gw)] = true
	return nil
}

func (f *fakePins) del(idx int, dst, gw netip.Addr) error {
	delete(f.routes, key(idx, dst, gw))
	return nil
}

func key(idx int, dst, gw netip.Addr) string {
	return strings.Join([]string{string(rune('0' + idx)), dst.String(), gw.String()}, " ")
}

func (f *fakePins) list() string {
	var out []string
	for k := range f.routes {
		out = append(out, k)
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}

// Every public remote gets one host route through the gateway, once; the
// local networks and IPv6 none; a dial is never refused.
func TestTheProxysRemotesArePinnedToTheGateway(t *testing.T) {
	f := &fakePins{gws: map[string]netip.Addr{"17": netip.MustParseAddr("192.0.2.1"), "8": netip.MustParseAddr("198.51.100.1")}, routes: map[string]bool{}}
	p := newPinnerWith(f, "17")
	for _, a := range []string{"203.0.113.5:19302", "203.0.113.5:443", "198.51.100.9:3478", "192.168.1.1:53", "10.66.66.1:53", "127.0.0.1:53", "[2001:db8::1]:443", "[::ffff:203.0.113.7]:443", "nonsense"} {
		if err := p.hook("udp", a); err != nil {
			t.Fatalf("%s refused: %v", a, err)
		}
	}
	if got, want := f.list(), "2 198.51.100.9 192.0.2.1, 2 203.0.113.5 192.0.2.1, 2 203.0.113.7 192.0.2.1"; got != want {
		t.Fatalf("pinned %s, want %s", got, want)
	}
	// Windows took the routes with the interface (a short Wi-Fi drop, no
	// "bind"): the next session's dial puts its route back.
	f.routes = map[string]bool{}
	p.hook("udp", "203.0.113.5:19302")
	if got := f.list(); got != "2 203.0.113.5 192.0.2.1" {
		t.Fatalf("after the routes went: %s", got)
	}
	// Another network: the old pins go, the next dial pins on the new one.
	p.move("8")
	if f.list() != "" {
		t.Fatalf("left on the old network: %s", f.list())
	}
	p.hook("udp4", "203.0.113.5:19302")
	if got := f.list(); got != "1 203.0.113.5 198.51.100.1" {
		t.Fatalf("after the move: %s", got)
	}
	p.close()
	if f.list() != "" {
		t.Fatalf("outlived the daemon: %s", f.list())
	}
	// No gateway, or the system refuses: the dial goes on unpinned.
	f.fail = true
	p.move("8")
	if err := p.hook("udp4", "203.0.113.5:19302"); err != nil || f.list() != "" {
		t.Fatalf("err %v, routes %s", err, f.list())
	}
	p.move("none")
	if err := p.hook("udp4", "203.0.113.5:19302"); err != nil {
		t.Fatal(err)
	}
}
