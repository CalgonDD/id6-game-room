package main

import (
	"net"
	"net/netip"
	"unsafe"

	"golang.org/x/sys/windows"
)

var connectivityHint = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetNetworkConnectivityHintForInterface")

func init() { noInternet = windowsNoInternet }

// windowsNoInternet reports whether Windows says the adapter with this address reaches no internet. Windows before 10
// version 2004 can't tell: then false.
func windowsNoInternet(ip netip.Addr) bool {
	if connectivityHint.Find() != nil {
		return false
	}
	adapters, _ := net.Interfaces()
	for _, adapter := range adapters {
		addrs, _ := adapter.Addrs()
		for _, a := range addrs {
			if p, err := netip.ParsePrefix(a.String()); err != nil || p.Addr() != ip {
				continue
			}
			var hint struct { // NL_NETWORK_CONNECTIVITY_HINT
				level, cost int32
				flags       [4]byte
			}
			status, _, _ := connectivityHint.Call(uintptr(adapter.Index), uintptr(unsafe.Pointer(&hint)))
			const none, localAccess = 1, 2
			return status == 0 && (hint.level == none || hint.level == localAccess)
		}
	}
	return false
}
