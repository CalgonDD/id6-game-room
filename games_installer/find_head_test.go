package main

import (
	"errors"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// carPorts answers Find car's connections: "host:port" to what that port says first. The gateways answer the search.
func carPorts(t *testing.T, gateways []string, open map[string]string) *[]string {
	t.Helper()
	oldDial, oldAsk := dialCar, askCar
	t.Cleanup(func() { dialCar, askCar = oldDial, oldAsk })
	askCar = func(enetLink) (_, _, _ []string) { return gateways, nil, nil }
	var lock sync.Mutex
	tried := new([]string)
	dialCar = func(_, host, port string, _ time.Duration) (net.Conn, error) {
		lock.Lock()
		defer lock.Unlock()
		*tried = append(*tried, host+":"+port)
		says, ok := open[host+":"+port]
		if !ok {
			return nil, errors.New("refused")
		}
		ours, theirs := net.Pipe()
		go func() { _, _ = theirs.Write([]byte(says)); theirs.Close() }()
		return ours, nil
	}
	return tried
}

const carSSH, homeSSH = "SSH-2.0-OpenSSH_5.2\r\n", "SSH-2.0-OpenSSH_9.6\r\n"

// No car has ever told Find car its head unit address, so its SSH port is tried.
func TestFindCarFindsTheHeadUnitBySSH(t *testing.T) {
	for _, c := range []struct {
		name, on string
		gateways []string
		open     map[string]string
		want     []endpoint
	}{
		{"cable", "169.254.1.2/16", []string{"169.254.78.76"}, map[string]string{"169.254.199.119:22": carSSH},
			[]endpoint{{"169.254.78.76", "169.254.199.119", "169.254.1.2", false}}},
		{"cable, SSH still locked", "169.254.1.2/16", []string{"169.254.78.76"}, nil,
			[]endpoint{{"169.254.78.76", "", "169.254.1.2", true}}},
		{"cable, SSH opened on the J5 only: the check says so, instead of calling the car locked", "169.254.1.2/16", []string{"169.254.78.76"},
			map[string]string{"169.254.199.99:22": carSSH}, []endpoint{{"169.254.78.76", "169.254.199.99", "169.254.1.2", false}}},
		{"cable, both parts of the head unit", "169.254.1.2/16", []string{"169.254.78.76"},
			map[string]string{"169.254.199.99:22": carSSH, "169.254.199.119:22": carSSH},
			[]endpoint{{"169.254.78.76", "169.254.199.119", "169.254.1.2", false}}},
		{"cable, no gateway", "169.254.1.2/16", nil, map[string]string{"169.254.199.119:22": carSSH},
			[]endpoint{{"", "169.254.199.119", "169.254.1.2", false}}},
		{"tethering: the J5 has port 6801 too, the main processor hasn't", "10.202.56.5/24", nil,
			map[string]string{"10.202.56.20:22": carSSH, "10.202.56.20:6801": "", "10.202.56.116:22": carSSH},
			[]endpoint{{"", "10.202.56.116", "10.202.56.5", false}}},
		{"Wi-Fi adapter that does not pass the J5's port 6801 on: of two that answer, the higher address", "192.168.16.50/24", nil,
			map[string]string{"192.168.16.100:22": carSSH, "192.168.16.101:22": carSSH},
			[]endpoint{{"", "192.168.16.101", "192.168.16.50", false}}},
		{"home network without a car", "192.168.1.5/24", nil, map[string]string{"192.168.1.9:22": homeSSH}, nil},
		{"the gateway answered, so any SSH there is the car's", "192.168.16.50/24", []string{"192.168.16.100"},
			map[string]string{"192.168.16.101:22": homeSSH},
			[]endpoint{{"192.168.16.100", "192.168.16.101", "192.168.16.50", false}}},
	} {
		onNetworks(t, c.on)
		carPorts(t, c.gateways, c.open)
		got, err := discover()
		if !slices.Equal(got, c.want) || (err == nil) != (c.want != nil) {
			t.Errorf("%s: got %v, %v; want %v", c.name, got, err, c.want)
		}
	}
}

// SSH was on, but the first try got no answer for 4 seconds and the next one worked. One
// missed try is not a locked car.
func TestACarWhoseSSHMissesTheFirstTriesIsNotCalledLocked(t *testing.T) {
	for _, c := range []struct{ on, gateway, head string }{
		{"169.254.1.2/16", "169.254.78.76", "169.254.199.119"},
		{"192.168.16.50/24", "192.168.16.100", "192.168.16.101"}, // a Wi-Fi adapter
	} {
		onNetworks(t, c.on)
		carPorts(t, []string{c.gateway}, map[string]string{c.head + ":22": carSSH})
		answers := dialCar
		var lock sync.Mutex
		misses := 2
		dialCar = func(local, host, port string, limit time.Duration) (net.Conn, error) {
			lock.Lock()
			miss := host == c.head && port == "22" && misses > 0
			if miss {
				misses--
			}
			lock.Unlock()
			if miss {
				return nil, errors.New("i/o timeout")
			}
			return answers(local, host, port, limit)
		}
		got, err := discover()
		if err != nil || len(got) != 1 || got[0].Head != c.head || got[0].NoSSH {
			t.Errorf("%s: got %v, %v", c.on, got, err)
		}
	}
}

// A network larger than 254 addresses: the ones around this device's own are tried.
func TestOnBigNetworksTheNearestAddressesAreTried(t *testing.T) {
	onNetworks(t, "10.20.30.5/8")
	tried := carPorts(t, nil, map[string]string{"10.20.30.116:22": carSSH})
	if got, err := discover(); err != nil || !slices.Equal(got, []endpoint{{"", "10.20.30.116", "10.20.30.5", false}}) {
		t.Fatal(got, err)
	}
	for _, at := range *tried {
		if !strings.HasPrefix(at, "10.20.30.") {
			t.Fatal("tried ", at)
		}
	}
}

func TestOtherPeoplesComputersOnAVPNAreNotTried(t *testing.T) {
	onNetworks(t, "25.25.86.174/8")
	noInternet = func(netip.Addr) bool { return true }
	tried := carPorts(t, nil, nil)
	if _, err := discover(); err != errNoReply || len(*tried) != 0 {
		t.Fatal(err, *tried)
	}
}

// An adapter that passes on connections but not the search (or a firewall that stops the replies): the gateway is
// found on its own port, and only when it speaks the car's protocol there.
func TestAGatewayThatDoesNotHearTheSearchIsFoundOnItsPort(t *testing.T) {
	onNetworks(t, "192.168.4.20/24")
	carPorts(t, nil, nil)
	dialCar = func(_, host, port string, _ time.Duration) (net.Conn, error) {
		answer := map[string][]byte{"192.168.4.2:6801": {0, 0, 0, 5, 0, 2, 0xf4, 0x63, 0x22, 0x17, 0x2a},
			"192.168.4.9:6801": []byte("HTTP/1.1 400 Bad Request")}[host+":"+port]
		if answer == nil {
			return nil, errors.New("refused")
		}
		ours, theirs := net.Pipe()
		go func() {
			defer theirs.Close()
			_, _ = theirs.Read(make([]byte, 64))
			_, _ = theirs.Write(answer)
		}()
		return ours, nil
	}
	if got, err := discover(); err != nil || !slices.Equal(got, []endpoint{{"192.168.4.2", "", "192.168.4.20", true}}) {
		t.Fatal(got, err)
	}
}

// The head unit told the search its address: that one is tried too, wherever it is on the cable.
func TestAHeadUnitThatAnswersElsewhereOnTheCableIsTried(t *testing.T) {
	onNetworks(t, "169.254.1.2/16")
	carPorts(t, nil, map[string]string{"169.254.88.7:22": carSSH})
	askCar = func(enetLink) (_, _, _ []string) {
		return []string{"169.254.78.76"}, []string{"169.254.88.7", "169.254.88.8"}, nil
	}
	if got, err := discover(); err != nil || !slices.Equal(got, []endpoint{{"169.254.78.76", "169.254.88.7", "169.254.1.2", false}}) {
		t.Fatal(got, err)
	}
}

// Someone who knows the head unit address from their SSH tool can connect and install when Find car found no gateway.
func TestGatewayAddressIsOptional(t *testing.T) {
	in, code := buildVehicleInput(actionInput{Head: "10.202.56.116"})
	if code != "" || in.Head != "10.202.56.116" {
		t.Fatal(code)
	}
	if _, code := buildVehicleInput(actionInput{Gateway: "169.254.78.76"}); code != "err_need_ips" {
		t.Fatal("no head unit address: " + code)
	}
	fixture := compatibilityFixture{app: []byte("n18 app"), core: []byte("n18 core"), display: "- original size: x=1280, y=480\n"}
	fixture.identifyOnly = identifyOnly{"NBTevo_N18092I", t}
	defer func(saved frameworkPair) { profiles["NBTevo_N18092I"] = saved }(profiles["NBTevo_N18092I"])
	profiles["NBTevo_N18092I"] = frameworkPair{digest(fixture.app), digest(fixture.core)}
	in.Version, in.DisplayResolution = "NBTevo_N18092I", "1280x480"
	if got := inspect(fixture, in, func(_, _ string) (string, error) { return "", errors.New("asked an empty gateway") }); !got.Ready {
		t.Fatal(got.Result)
	}
	// On the phone's or an adapter's network the gateway can name the J5's address; uname tells the two apart.
	in.Gateway = "10.202.56.30"
	if got := inspect(fixture, in, func(_, _ string) (string, error) { return "10.202.56.20", nil }); !got.Ready {
		t.Fatal(got.Result)
	}
}
