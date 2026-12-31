package main

import (
	"errors"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// onNetworks gives this machine the listed addresses (CIDR) and stops every car socket before it sends anything;
// it returns how many sockets got that far.
func onNetworks(t *testing.T, cidrs ...string) *int {
	t.Helper()
	shortWaits(t)
	oldAddrs, oldControl, oldDial := localAddrs, beforeSocket, dialCar
	oldReady, oldWaiting, oldNoInternet := addressReady, waitingForAddress, noInternet
	t.Cleanup(func() {
		localAddrs, beforeSocket, dialCar = oldAddrs, oldControl, oldDial
		addressReady, waitingForAddress, noInternet = oldReady, oldWaiting, oldNoInternet
	})
	addressReady = func(netip.Addr) bool { return true }
	waitingForAddress = func() bool { return false }
	noInternet = func(netip.Addr) bool { return false }
	dialCar = func(_, _, _ string, _ time.Duration) (net.Conn, error) { return nil, errors.New("no car") }
	localAddrs = func() ([]net.Addr, error) {
		var list []net.Addr
		for _, c := range cidrs {
			ip, n, err := net.ParseCIDR(c)
			if err != nil {
				t.Fatal(err)
			}
			list = append(list, &net.IPNet{IP: ip, Mask: n.Mask})
		}
		return list, nil
	}
	sockets := new(int)
	beforeSocket = func() error { *sockets++; return errors.New("stop here") }
	return sockets
}

// A Wi-Fi ENET adapter can put the car on 192.168.16.x.
func TestDialLeavesOnlyOnANetworkThisDeviceIsOn(t *testing.T) {
	for _, c := range []struct {
		name, on, local, host string
		dials                 bool
	}{
		{"adapter's network", "192.168.16.50/24", "", "192.168.16.100", true},
		{"adapter's network, bound", "192.168.16.50/24", "192.168.16.50", "192.168.16.100", true},
		{"phone with Ethernet tethering on", "10.202.56.5/24", "10.202.56.5", "10.202.56.116", true},
		{"link-local as before", "192.168.1.5/24", "", "169.254.199.119", true},
		{"another private network", "192.168.1.5/24", "", "192.168.16.100", false},
		{"public address", "192.168.16.50/24", "", "8.8.8.8", false},
		{"public address on this device's own network", "25.25.86.174/8", "", "25.1.1.1", false},
		{"this device itself", "192.168.16.50/24", "", "192.168.16.50", false},
		{"the broadcast address", "192.168.16.50/24", "", "192.168.16.255", false},
		{"the network address", "192.168.16.50/24", "", "192.168.16.0", false},
		{"cable address to the adapter's network", "192.168.16.50/24", "169.254.1.2", "192.168.16.100", false},
		{"adapter's address to the cable", "192.168.16.50/24", "192.168.16.50", "169.254.199.119", false},
	} {
		sockets := onNetworks(t, c.on)
		_, err := enetDial(c.local, c.host, "22", time.Second)
		if err == nil || (*sockets == 1) != c.dials || strings.Contains(err.Error(), "stop here") != c.dials {
			t.Errorf("%s: %d sockets, %v", c.name, *sockets, err)
		}
	}
}

func TestFindCarTriesTheCableBeforeOtherNetworks(t *testing.T) {
	sockets := onNetworks(t, "169.254.1.2/16", "192.168.16.50/24", "25.25.86.174/8", "127.0.0.1/8")
	if _, err := discover(); err != errNoReply {
		t.Fatal(err)
	}
	if *sockets != 2 { // the cable, then the private network; never the public address or loopback
		t.Fatalf("%d sockets", *sockets)
	}
}

func TestCarLinkRange(t *testing.T) {
	link := enetLink{netip.MustParseAddr("192.168.16.50"), netip.MustParsePrefix("192.168.16.0/24")}
	if got := link.broadcast().String(); got != "192.168.16.255" {
		t.Fatal(got)
	}
	// An adapter that translates addresses: the car reports its own 169.254 address, which is no use on this side.
	if link.has(netip.MustParseAddr("169.254.199.119")) || !link.has(netip.MustParseAddr("192.168.16.101")) {
		t.Fatal("wrong range")
	}
	cable := enetLink{netip.MustParseAddr("169.254.1.2"), linkLocalNet}
	if got := cable.broadcast().String(); got != "169.254.255.255" {
		t.Fatal(got)
	}
}

func appsNamed(t *testing.T, names ...string) []plugin {
	t.Helper()
	selected, err := selectedApps(names)
	if err != nil {
		t.Fatal(err)
	}
	return selected
}

type noCarCommands struct{ t *testing.T }

func (r noCarCommands) run(cmd string, _ []byte, _ int) ([]byte, error) {
	r.t.Fatalf("command sent for a refused address: %s", cmd)
	return nil, nil
}

// The car only knows its own 169.254 network: a Wi-Fi adapter's address must never be saved on it.
func TestInstallNeverSavesAnAdapterAddress(t *testing.T) {
	car := shellFixture{dir: t.TempDir()}
	saved := filepath.Join(car.dir, "Plugins", "GameRoom")
	if err := os.MkdirAll(saved, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ onCar, gateway, want string }{
		{"\n", "192.168.16.100", ""},
		{"\n", "", ""}, // Find car found no gateway
		{"\n", "169.254.21.3", "169.254.21.3"},
		{"169.254.21.3\n", "192.168.16.100", "169.254.21.3"}, // an address saved over the cable is kept
		{"169.254.21.3\n", j5Address, "169.254.21.3"},        // the J5 co-processor is never the gateway
	} {
		if err := os.WriteFile(filepath.Join(saved, "gateway-ip.txt"), []byte(c.onCar), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := gatewayForCar(car, c.gateway); got != c.want {
			t.Fatalf("gateway %q with %q on the car: %q, want %q", c.gateway, c.onCar, got, c.want)
		}
	}
	if _, err := install(noCarCommands{t}, "8.8.8.8", panel{1280, 480}, false, appsNamed(t, "GameRoom")); err == nil {
		t.Fatal("public gateway accepted")
	}
}
