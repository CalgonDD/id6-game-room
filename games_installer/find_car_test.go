package main

import (
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func shortWaits(t *testing.T) {
	t.Helper()
	oldLink, oldAsk, oldListen := linkWait, askEvery, askListen
	t.Cleanup(func() { linkWait, askEvery, askListen = oldLink, oldAsk, oldListen })
	linkWait, askEvery, askListen = 0, 60*time.Millisecond, 120*time.Millisecond
}

// announcement is a DoIP vehicle announcement with a made-up VIN.
func announcement() []byte {
	return append([]byte{0x02, 0xfd, 0, 4, 0, 0, 0, 32}, append([]byte("WBATEST0000000000"), make([]byte, 15)...)...)
}

// fakeCar is a car on the test link 127.0.0.4/30: it hears questions on .7 (the link's broadcast address) and answers
// from .5, but not the first skip ones.
func fakeCar(t *testing.T, skip int, bmw, doip []byte) (enetLink, *int) {
	t.Helper()
	oldCar, oldDoIP := carPort, doipPort
	t.Cleanup(func() { carPort, doipPort = oldCar, oldDoIP })
	says, err := net.ListenPacket("udp4", "127.0.0.5:0")
	if err != nil {
		t.Skip("no loopback addresses to test with: ", err)
	}
	t.Cleanup(func() { says.Close() })
	asked := new(int)
	for _, c := range []struct {
		port     *int
		question string
		answer   []byte
	}{{&carPort, string(askBMW), bmw}, {&doipPort, string(askDoIP), doip}} {
		hears, err := net.ListenPacket("udp4", "127.0.0.7:0")
		if err != nil {
			t.Skip("no loopback addresses to test with: ", err)
		}
		*c.port = hears.LocalAddr().(*net.UDPAddr).Port
		var done sync.WaitGroup
		done.Go(func() {
			buf := make([]byte, 64)
			heard, last := 0, time.Time{}
			for {
				n, from, err := hears.ReadFrom(buf)
				if err != nil {
					return
				}
				if time.Since(last) > askEvery/2 { // each question goes to the range and to everyone: count it once
					heard++
				}
				last = time.Now()
				if string(buf[:n]) != c.question {
					t.Errorf("asked %x", buf[:n])
				}
				if c.port == &carPort {
					*asked = heard
				}
				if heard > skip && c.answer != nil {
					_, _ = says.WriteTo(c.answer, from)
				}
			}
		})
		t.Cleanup(func() { hears.Close(); done.Wait() })
	}
	return enetLink{netip.MustParseAddr("127.0.0.1"), netip.MustParsePrefix("127.0.0.4/30")}, asked
}

func TestTheCarIsAskedAgainWhenItMissesAQuestion(t *testing.T) {
	shortWaits(t)
	link, asked := fakeCar(t, 2, append([]byte{0, 0, 0, 50, 0, 0x11}, "DIAGADR10BMWMAC000000000000"...), nil)
	gateways, heads, doip := broadcast(link)
	if !slices.Equal(gateways, []string{"127.0.0.5"}) || heads != nil || doip != nil || *asked != 3 {
		t.Fatal(gateways, heads, doip, *asked)
	}
}

func TestASecondQuestionIsNotSentOnceTheCarAnswered(t *testing.T) {
	shortWaits(t)
	link, asked := fakeCar(t, 0, append([]byte{0, 0, 0, 50, 0, 0x11}, "DIAGADR63BMWMAC000000000000"...), nil)
	if _, heads, _ := broadcast(link); !slices.Equal(heads, []string{"127.0.0.5"}) || *asked != 1 {
		t.Fatal(heads, *asked)
	}
}

func TestANewerCarAnswersTheDoIPQuestion(t *testing.T) {
	shortWaits(t)
	link, _ := fakeCar(t, 0, nil, announcement())
	if gateways, heads, doip := broadcast(link); gateways != nil || heads != nil || !slices.Equal(doip, []string{"127.0.0.5"}) {
		t.Fatal(gateways, heads, doip)
	}
}

func TestOnlyAVehicleAnnouncementCountsAsADoIPCar(t *testing.T) {
	change := func(at int, to byte) []byte { b := announcement(); b[at] = to; return b }
	for name, c := range map[string]struct {
		data []byte
		want bool
	}{
		"announcement":       {announcement(), true},
		"with the sync byte": {append(change(7, 33), 0), true},
		"our own question":   {askDoIP, false},
		"another type":       {change(3, 1), false},
		"wrong inverse":      {change(1, 0xfc), false},
		"cut short":          {announcement()[:39], false},
		"claims more":        {change(7, 33), false},
		"BMW's own reply":    {append([]byte{0, 0, 0, 50, 0, 0x11}, strings.Repeat("x", 50)...), false},
		"empty":              {nil, false},
	} {
		if got := isDoIPCar(c.data); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// A gateway address that does not answer on port 6801 stops an install. A newer car's gateway without that port
// still proves the car is on this connection.
func TestANewerCarsGatewayIsUsedOnlyWithPort6801(t *testing.T) {
	for name, c := range map[string]struct {
		open map[string]string
		want endpoint
	}{
		"with 6801":        {map[string]string{"169.254.5.5:6801": "", "169.254.199.119:22": carSSH}, endpoint{"169.254.5.5", "169.254.199.119", "169.254.1.2", false}},
		"without":          {map[string]string{"169.254.199.119:22": carSSH}, endpoint{"", "169.254.199.119", "169.254.1.2", false}},
		"without, SSH off": {nil, endpoint{"", "", "169.254.1.2", true}},
	} {
		onNetworks(t, "169.254.1.2/16")
		carPorts(t, nil, c.open)
		askCar = func(enetLink) (_, _, _ []string) { return nil, nil, []string{"169.254.5.5"} }
		if got, err := discover(); err != nil || !slices.Equal(got, []endpoint{c.want}) {
			t.Errorf("%s: %v, %v", name, got, err)
		}
	}
}

// Windows takes seconds to give a cable that was just plugged in its address; home Wi-Fi is there all along.
func TestFindCarWaitsForACableJustPluggedIn(t *testing.T) {
	onNetworks(t, "192.168.1.5/24")
	carPorts(t, nil, nil)
	linkWait, askEvery = 5*time.Second, 10*time.Millisecond
	asked := map[string]int{}
	askCar = func(l enetLink) (gateways, _, _ []string) {
		asked[l.ip.String()]++
		if l.net == linkLocalNet {
			return []string{"169.254.78.76"}, nil, nil
		}
		return nil, nil, nil
	}
	home, lists := localAddrs, 0
	localAddrs = func() ([]net.Addr, error) {
		list, err := home()
		if lists++; lists > 5 {
			_, n, _ := net.ParseCIDR("169.254.0.0/16")
			list = append(list, &net.IPNet{IP: net.ParseIP("169.254.1.2"), Mask: n.Mask})
		}
		return list, err
	}
	got, err := discover()
	if err != nil || !slices.Equal(got, []endpoint{{"169.254.78.76", "", "169.254.1.2", true}}) || asked["192.168.1.5"] != 1 {
		t.Fatal(got, err, asked)
	}
}

// Two connections without internet: the one the car answers on is kept, whichever is listed first.
func TestTheConnectionThatAnswersIsTheCars(t *testing.T) {
	onNetworks(t, "192.168.50.7/24", "192.168.16.50/24")
	carPorts(t, nil, nil)
	askCar = func(l enetLink) (gateways, _, _ []string) {
		if l.ip.String() == "192.168.16.50" {
			gateways = []string{"192.168.16.100"}
		}
		return
	}
	if got, err := discover(); err != nil || !slices.Equal(got, []endpoint{{"192.168.16.100", "", "192.168.16.50", true}}) {
		t.Fatal(got, err)
	}
}

func TestFindCarSaysWhichStepFailed(t *testing.T) {
	onNetworks(t)
	if _, err := discover(); err != errNoLink {
		t.Fatal(err)
	}
	onNetworks(t, "192.168.1.5/24")
	carPorts(t, nil, nil)
	if _, err := discover(); err != errNoReply {
		t.Fatal(err)
	}
}

// Every connection without internet is asked, whatever its addresses; one with internet only when
// its addresses are private (home Wi-Fi: nothing there answers).
func TestEveryRangeWithoutInternetIsAsked(t *testing.T) {
	for _, c := range []struct {
		on      string
		offline bool
		asks    bool
	}{
		{"11.0.0.5/24", true, true}, {"100.64.0.5/24", true, true}, {"172.40.1.5/16", true, true}, {"25.25.86.174/8", true, true},
		{"11.0.0.5/24", false, false}, {"100.64.0.5/24", false, false}, {"8.8.8.9/24", false, false},
		{"192.168.1.5/24", false, true}, {"10.1.2.3/8", false, true}, {"169.254.1.2/16", false, true},
		{"100.101.102.103/32", true, false}, {"127.0.0.1/8", true, false}, {"0.0.0.0/8", true, false}, {"224.0.0.5/24", true, false},
	} {
		onNetworks(t, c.on)
		noInternet = func(netip.Addr) bool { return c.offline }
		carPorts(t, nil, nil)
		asked := false
		askCar = func(enetLink) (_, _, _ []string) { asked = true; return nil, nil, nil }
		if _, _ = discover(); asked != c.asks {
			t.Errorf("%s, no internet %v: asked %v", c.on, c.offline, asked)
		}
	}
}

func TestACarInAnyRangeCanBeUsedOnlyOnItsOwnNetwork(t *testing.T) {
	sockets := onNetworks(t, "11.0.0.5/24")
	noInternet = func(netip.Addr) bool { return true }
	if _, err := enetDial("11.0.0.5", "11.0.0.100", "22", time.Second); err == nil || *sockets != 1 {
		t.Fatal(err, *sockets)
	}
	for _, host := range []string{"11.0.1.100", "8.8.8.8", "11.0.0.5", "11.0.0.255"} {
		if _, err := enetDial("", host, "22", time.Second); err == nil || *sockets != 1 {
			t.Errorf("%s: %v, %d sockets", host, err, *sockets)
		}
	}
}

// Windows lists a new address seconds before it can be used, and the addresses of unplugged adapters all the time.
func TestAnAddressThatIsNotReadyIsTriedAgainLater(t *testing.T) {
	onNetworks(t, "169.254.1.2/16")
	carPorts(t, []string{"169.254.78.76"}, nil)
	linkWait, askEvery = 5*time.Second, 10*time.Millisecond
	looks := 0
	addressReady = func(netip.Addr) bool { looks++; return looks > 3 }
	if got, err := discover(); err != nil || len(got) != 1 {
		t.Fatal(got, err)
	}
	linkWait = 0
	addressReady = func(netip.Addr) bool { return false }
	if _, err := discover(); err != errNoLink {
		t.Fatal(err)
	}
}

// A plugged-in cable that has no address yet: Windows can need half a minute to give up on DHCP.
func TestFindCarWaitsLongerWhileACableHasNoAddressYet(t *testing.T) {
	onNetworks(t)
	linkWait, askEvery = 50*time.Millisecond, 10*time.Millisecond
	took := func() time.Duration { start := time.Now(); _, _ = discover(); return time.Since(start) }
	if d := took(); d > 140*time.Millisecond {
		t.Fatal("waited for nothing: ", d)
	}
	waitingForAddress = func() bool { return true }
	if d := took(); d < 145*time.Millisecond {
		t.Fatal("gave up after ", d)
	}
}
