package main

import (
	"net/netip"
	"slices"
	"testing"
)

// RFC 3927 keeps 169.254.0.x and 169.254.255.x for later use, but adapters and cars do sit there (a fixed address,
// some ENET adapters): they are ordinary cable addresses. Only the range's own two addresses are no device's.
func TestReservedLinkLocalRangesAreOrdinaryCableAddresses(t *testing.T) {
	for _, text := range []string{"169.254.0.10", "169.254.255.20"} {
		if _, err := usableIP(text); err != nil {
			t.Errorf("usableIP(%s): %v", text, err)
		}
		if _, err := carAddr(text); err != nil {
			t.Errorf("carAddr(%s): %v", text, err)
		}
	}
	for _, text := range []string{"169.254.0.0", "169.254.255.255"} {
		if _, err := usableIP(text); err == nil {
			t.Errorf("usableIP(%s) accepted the range's own address", text)
		}
	}
	cable := enetLink{netip.MustParseAddr("169.254.0.10"), linkLocalNet}
	if !cable.has(netip.MustParseAddr("169.254.255.20")) || cable.has(cable.ip) || cable.has(cable.broadcast()) {
		t.Error("wrong range")
	}
	onNetworks(t, "169.254.0.10/16")
	carPorts(t, []string{"169.254.255.20"}, nil)
	if got, err := discover(); err != nil || !slices.Equal(got, []endpoint{{"169.254.255.20", "", "169.254.0.10", true}}) {
		t.Fatal(got, err)
	}
}

// A Wi-Fi ENET adapter with a range of its own: everything in 169.254.255.x with mask
// 255.255.255.0 - router .1, head unit .101, gateway .102, phone .104.
func TestWiFiAdapterIn169254255IsFound(t *testing.T) {
	onNetworks(t, "169.254.255.104/24")
	carPorts(t, []string{"169.254.255.102"}, map[string]string{"169.254.255.101:22": carSSH})
	got, err := discover()
	if err != nil || !slices.Equal(got, []endpoint{{"169.254.255.102", "169.254.255.101", "169.254.255.104", false}}) {
		t.Fatal(got, err)
	}
	for _, text := range []string{"169.254.255.101", "169.254.255.102"} {
		if _, err := carAddr(text); err != nil {
			t.Errorf("carAddr(%s): %v", text, err)
		}
	}
}

// A typed-in 169.254 address with a small mask on a cable: the car is still found outside that mask, as before.
func TestCableWithASmallMaskStillFindsTheCar(t *testing.T) {
	onNetworks(t, "169.254.199.100/24")
	carPorts(t, []string{"169.254.21.3"}, map[string]string{mainHead + ":22": carSSH})
	got, err := discover()
	if err != nil || !slices.Equal(got, []endpoint{{"169.254.21.3", mainHead, "169.254.199.100", false}}) {
		t.Fatal(got, err)
	}
}

// The adapter's own router answers SSH too (newer OpenSSH): it is never taken for the head unit.
func TestWiFiAdapterRouterIsNotTheHeadUnit(t *testing.T) {
	onNetworks(t, "169.254.255.104/24")
	carPorts(t, []string{"169.254.255.102"}, map[string]string{"169.254.255.1:22": homeSSH, "169.254.255.101:22": carSSH})
	got, err := discover()
	if err != nil || !slices.Equal(got, []endpoint{{"169.254.255.102", "169.254.255.101", "169.254.255.104", false}}) {
		t.Fatal(got, err)
	}
}

// A typed-in 169.254 address with a small mask on a cable, SSH still locked: only the head unit's two addresses are
// tried, as before. The addresses around this device's are an adapter's only when the car's gateway is among them.
func TestCableWithASmallMaskTriesNoOtherAddress(t *testing.T) {
	onNetworks(t, "169.254.199.100/24")
	tried := carPorts(t, []string{"169.254.21.3"}, nil)
	if got, err := discover(); err != nil || !slices.Equal(got, []endpoint{{"169.254.21.3", "", "169.254.199.100", true}}) {
		t.Fatal(got, err)
	}
	for _, dial := range *tried {
		if dial != mainHead+":22" && dial != j5Address+":22" && dial != "169.254.21.3:6801" {
			t.Fatalf("tried %s", dial)
		}
	}
}

// The adapter lets no search answer through: the head unit is still found among its few addresses by its old SSH.
func TestWiFiAdapterWithNoSearchAnswer(t *testing.T) {
	onNetworks(t, "169.254.255.104/24")
	carPorts(t, nil, map[string]string{"169.254.255.1:22": homeSSH, "169.254.255.101:22": carSSH})
	if got, err := discover(); err != nil || !slices.Equal(got, []endpoint{{"", "169.254.255.101", "169.254.255.104", false}}) {
		t.Fatal(got, err)
	}
}
