//go:build windows

package main

import (
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	iphlpapi                     = windows.NewLazySystemDLL("iphlpapi.dll")
	procInitializeIpForwardEntry = iphlpapi.NewProc("InitializeIpForwardEntry")
	procCreateIpForwardEntry2    = iphlpapi.NewProc("CreateIpForwardEntry2")
	procDeleteIpForwardEntry2    = iphlpapi.NewProc("DeleteIpForwardEntry2")
)

const (
	errObjectExists = syscall.Errno(5010) // ERROR_OBJECT_ALREADY_EXISTS
	errNotFound     = syscall.Errno(1168) // ERROR_NOT_FOUND
)

// The app mode on Windows: bind_device is the physical interface's index.
func newPinner(dev string) *pinner {
	if dev == "" {
		return nil
	}
	return newPinnerWith(winPins{}, dev)
}

type winPins struct{}

func (winPins) gateway(dev string) (int, netip.Addr, error) {
	idx, err := strconv.Atoi(dev)
	if err != nil || idx <= 0 {
		return 0, netip.Addr{}, fmt.Errorf("%q is no interface index", dev)
	}
	size := uint32(16 << 10)
	for range 4 {
		buf := make([]byte, size)
		first := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC,
			windows.GAA_FLAG_INCLUDE_GATEWAYS|windows.GAA_FLAG_SKIP_ANYCAST|windows.GAA_FLAG_SKIP_MULTICAST|windows.GAA_FLAG_SKIP_DNS_SERVER,
			0, first, &size)
		if err == windows.ERROR_BUFFER_OVERFLOW {
			continue
		}
		if err != nil {
			return 0, netip.Addr{}, err
		}
		for a := first; a != nil; a = a.Next {
			if int(a.IfIndex) != idx {
				continue
			}
			for g := a.FirstGatewayAddress; g != nil; g = g.Next {
				if ip, ok := netip.AddrFromSlice(g.Address.IP()); ok && ip.Unmap().Is4() && !ip.IsUnspecified() {
					return idx, ip.Unmap(), nil
				}
			}
			return 0, netip.Addr{}, fmt.Errorf("interface %d has no IPv4 gateway", idx)
		}
		return 0, netip.Addr{}, fmt.Errorf("no interface %d", idx)
	}
	return 0, netip.Addr{}, errors.New("GetAdaptersAddresses: the buffer keeps growing")
}

func hostRoute(idx int, dst, gw netip.Addr) windows.MibIpForwardRow2 {
	var row windows.MibIpForwardRow2
	procInitializeIpForwardEntry.Call(uintptr(unsafe.Pointer(&row)))
	row.InterfaceIndex = uint32(idx)
	put4(&row.DestinationPrefix.Prefix, dst)
	row.DestinationPrefix.PrefixLength = 32
	put4(&row.NextHop, gw)
	// The app's mark for its routes through the gateway (cmd/vkturn,
	// ourGatewayMetric): a daemon killed outright leaves these, and the
	// service's next start removes what carries it.
	row.Metric = 47
	row.Protocol = windows.MIB_IPPROTO_NETMGMT
	return row
}

func put4(dst *windows.RawSockaddrInet, a netip.Addr) {
	b := (*[28]byte)(unsafe.Pointer(dst))
	*b = [28]byte{}
	dst.Family = windows.AF_INET
	v := a.As4()
	copy(b[4:8], v[:])
}

func (winPins) add(idx int, dst, gw netip.Addr) error {
	row := hostRoute(idx, dst, gw)
	if r, _, _ := procCreateIpForwardEntry2.Call(uintptr(unsafe.Pointer(&row))); r != 0 && syscall.Errno(r) != errObjectExists {
		return syscall.Errno(r)
	}
	return nil
}

func (winPins) del(idx int, dst, gw netip.Addr) error {
	row := hostRoute(idx, dst, gw)
	if r, _, _ := procDeleteIpForwardEntry2.Call(uintptr(unsafe.Pointer(&row))); r != 0 && syscall.Errno(r) != errNotFound {
		return syscall.Errno(r)
	}
	return nil
}
