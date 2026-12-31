package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type endpoint struct {
	Gateway string
	Head    string
	Local   string
	NoSSH   bool // the car answered, but SSH did not where its head unit was looked for
}

func usableIP(text string) (netip.Addr, error) {
	ip, err := netip.ParseAddr(text)
	if err != nil || !ip.Is4() || !ip.IsLinkLocalUnicast() {
		return netip.Addr{}, because("badaddress", errors.New("use an ENET IPv4 address in 169.254.x.x"))
	}
	// 169.254.0.x and 169.254.255.x are ordinary addresses here: only the range's own two are no device's.
	if ip == linkLocalNet.Addr() || ip == netip.AddrFrom4([4]byte{169, 254, 255, 255}) {
		return netip.Addr{}, because("badaddress", errors.New("use a usable ENET link-local address"))
	}
	return ip, nil
}

var linkLocalNet = netip.MustParsePrefix("169.254.0.0/16")

// carAddr accepts an address the car can have: 169.254.x.x on a cable, a private one when a Wi-Fi ENET adapter runs its
// own network (such as 192.168.16.x), or any other on a network without internet this device is on. Never an address
// on the internet.
func carAddr(text string) (netip.Addr, error) {
	if ip, err := usableIP(text); err == nil {
		return ip, nil
	}
	if ip, err := netip.ParseAddr(text); err == nil && ip.Is4() && !ip.IsLinkLocalUnicast() {
		if ip.IsPrivate() {
			return ip, nil
		}
		_, others, _ := enetLinks()
		if slices.ContainsFunc(others, func(l enetLink) bool { return l.net.Contains(ip) }) {
			return ip, nil
		}
	}
	return netip.Addr{}, because("badaddress", errors.New("use the car's ENET IPv4 address: 169.254.x.x, or the address a Wi-Fi ENET adapter gives it"))
}

// noInternet reports whether the network this device's address ip is on is known to reach no internet
// (internet_windows.go).
var noInternet = func(netip.Addr) bool { return false }

// enetLink is this device's side of a network the car can be on. ip is empty when no adapter was looked up.
type enetLink struct {
	ip  netip.Addr
	net netip.Prefix
}

// has reports whether ip can be another device on the link.
func (l enetLink) has(ip netip.Addr) bool {
	if l.net == linkLocalNet {
		_, err := usableIP(ip.String())
		return err == nil && ip != l.ip
	}
	return l.net.Contains(ip) && ip != l.ip && ip != l.net.Masked().Addr() && ip != l.broadcast()
}

func (l enetLink) broadcast() netip.Addr {
	b := l.net.Addr().As4()
	binary.BigEndian.PutUint32(b[:], binary.BigEndian.Uint32(b[:])|uint32(uint64(1)<<(32-l.net.Bits())-1))
	return netip.AddrFrom4(b)
}

// near lists the addresses to try one by one: the link's own, at most the 254 around this device's. None on a large
// network outside the private ranges: that is a VPN (Hamachi: 25.0.0.0/8) with other people's computers.
func (l enetLink) near() (hosts []string) {
	if l.net.Bits() < 24 && !l.ip.IsPrivate() {
		return nil
	}
	block, _ := l.ip.Prefix(max(l.net.Bits(), 24))
	for ip := block.Addr(); block.Contains(ip); ip = ip.Next() {
		if l.has(ip) {
			hosts = append(hosts, ip.String())
		}
	}
	return hosts
}

// enetLinks lists the networks this device is on that a car can be on too: 169.254 ones, and the others: private ones,
// and any other range without internet.
func enetLinks() (cable, others []enetLink, err error) {
	addrs, err := localAddrs()
	if err != nil {
		return nil, nil, err
	}
	seen := map[netip.Addr]bool{}
	for _, addr := range addrs {
		prefix, e := netip.ParsePrefix(addr.String())
		if e != nil {
			continue
		}
		ip := prefix.Addr().Unmap()
		if seen[ip] || !ip.Is4() {
			continue
		}
		seen[ip] = true
		if _, e := usableIP(ip.String()); e == nil {
			cable = append(cable, enetLink{ip, linkLocalNet})
		} else if ip.IsGlobalUnicast() && prefix.Bits() <= 30 && (ip.IsPrivate() || noInternet(ip)) {
			others = append(others, enetLink{ip, prefix})
		}
	}
	return cable, others, nil
}

// adapterNet is the small network (mask 255.255.255.0 or smaller) this device's 169.254 address local is on, when it
// is: a Wi-Fi ENET adapter that hands out 169.254 addresses of its own (169.254.255.x,
// router .1, head unit .101, gateway .102). The head unit is then one of its few addresses, not the cable's usual one.
// It counts only with the car's gateway among those addresses: a cable with a typed-in address and a small mask has
// the gateway elsewhere in 169.254, and stays as it was.
func adapterNet(local netip.Addr, gateways ...string) (enetLink, bool) {
	small, ok := smallNet(local)
	return small, ok && slices.ContainsFunc(gateways, func(g string) bool {
		ip, err := netip.ParseAddr(g)
		return err == nil && small.net.Contains(ip)
	})
}

func smallNet(local netip.Addr) (enetLink, bool) {
	addrs, _ := localAddrs()
	for _, addr := range addrs {
		prefix, err := netip.ParsePrefix(addr.String())
		if err == nil && prefix.Addr().Unmap() == local && local.IsLinkLocalUnicast() && prefix.Bits() >= 24 && prefix.Bits() <= 30 {
			return enetLink{local, netip.PrefixFrom(local, prefix.Bits()).Masked()}, true
		}
	}
	return enetLink{}, false
}

// linkTo finds the link host is on. Outside 169.254 an address counts only on a network this device is itself on, so
// nothing for the car is ever routed further.
func linkTo(host string) (enetLink, error) {
	ip, err := carAddr(host)
	if err != nil {
		return enetLink{}, err
	}
	if ip.IsLinkLocalUnicast() {
		return enetLink{net: linkLocalNet}, nil
	}
	_, others, err := enetLinks()
	if err != nil {
		return enetLink{}, err
	}
	for _, l := range others {
		if l.has(ip) {
			return l, nil
		}
	}
	return enetLink{}, because("nolink", errors.New(host+" is not on a network this device is connected to; check the ENET cable or join the Wi-Fi adapter's network"))
}

// localAddrs lists this machine's addresses; tests set it.
var localAddrs = net.InterfaceAddrs

// beforeSocket runs before a car socket sends anything; tests stop it there, so they never reach a real network.
var beforeSocket = func() error { return nil }

// Find car's two ways to fail; the page has a text for each.
var (
	errNoLink  = errors.New("no connection the car could be on")
	errNoReply = errors.New("no car answered on any connection")
)

// Find car's waits; tests shorten them.
var (
	linkWait  = 10 * time.Second        // for a cable just plugged in or an adapter just joined to get its address
	askEvery  = time.Second             // between the askTimes questions
	askListen = 1800 * time.Millisecond // for answers, after the last question
)

const askTimes = 3

// addressReady reports whether ip can be used yet. Windows also lists an address it is still checking, and those of
// unplugged adapters. Tests replace this and the next one.
var addressReady = func(ip netip.Addr) bool {
	c, err := net.ListenPacket("udp4", ip.String()+":0")
	if err != nil {
		return false
	}
	c.Close()
	return true
}

// waitingForAddress reports whether a connected adapter has no usable address yet. A cable to a car gets one only once
// Windows gives up on DHCP.
var waitingForAddress = func() bool {
	adapters, _ := net.Interfaces()
	for _, adapter := range adapters {
		if adapter.Flags&net.FlagRunning == 0 || adapter.Flags&net.FlagLoopback != 0 || len(adapter.HardwareAddr) == 0 {
			continue
		}
		addrs, err := adapter.Addrs()
		if err == nil && !slices.ContainsFunc(addrs, func(a net.Addr) bool {
			p, err := netip.ParsePrefix(a.String())
			return err == nil && p.Addr().Is4() && addressReady(p.Addr())
		}) {
			return true
		}
	}
	return false
}

// discover asks for the car on every connection it could be on, cables first; the car is the only thing that answers,
// so the connection it answers on is the car's. Connections that appear within linkWait are asked too, or within three
// times that while a connected adapter has no address yet.
func discover() ([]endpoint, error) {
	asked := map[netip.Addr]bool{}
	fresh := func(links []enetLink) (out []enetLink) {
		for _, l := range links {
			if !asked[l.ip] && addressReady(l.ip) {
				asked[l.ip] = true
				out = append(out, l)
			}
		}
		return out
	}
	for start := time.Now(); ; time.Sleep(askEvery / 2) {
		cable, others, err := enetLinks()
		if err != nil {
			return nil, err
		}
		results := discoverOn(fresh(cable))
		if len(results) == 0 {
			// A Wi-Fi ENET adapter can have its own range. Only a car answers these questions, so asking on
			// home Wi-Fi too finds nothing there.
			results = discoverOn(fresh(others))
		}
		if len(results) > 0 {
			return results, nil
		}
		if waited := time.Since(start); waited >= 3*linkWait || waited >= linkWait && !waitingForAddress() {
			if len(asked) == 0 {
				return nil, errNoLink
			}
			return nil, errNoReply
		}
	}
}

func discoverOn(links []enetLink) []endpoint {
	var wg sync.WaitGroup
	var lock sync.Mutex
	var results []endpoint
	for _, link := range links {
		wg.Go(func() {
			local := link.ip.String()
			gateways, heads, doip := askCar(link)
			for _, ip := range doip {
				// A newer car's gateway. It counts as one when port 6801 answers; without that it only shows the car is here.
				if slices.Contains(gateways, ip) {
					continue
				}
				if c, err := dialCar(local, ip, "6801", 2*time.Second); err == nil {
					c.Close()
					gateways = append(gateways, ip)
				}
			}
			if len(gateways)+len(heads)+len(doip) == 0 && link.net != linkLocalNet {
				gateways = gatewaysByPort(link)
			}
			carHere := len(gateways)+len(heads)+len(doip) > 0
			bySSH := sshHead(link, gateways, heads, carHere)
			if len(gateways) == 0 && (bySSH != "" || carHere) {
				gateways = []string{""} // the head unit alone is enough to connect and install
			}
			for _, gateway := range gateways {
				head := bySSH
				if head == "" && gateway != "" {
					head = headIP(local, gateway)
				}
				if head == "" && len(gateways) == 1 && len(heads) == 1 {
					head = heads[0]
				}
				lock.Lock()
				results = append(results, endpoint{gateway, head, local, bySSH == ""})
				lock.Unlock()
			}
		})
	}
	wg.Wait()
	sort.Slice(results, func(i, j int) bool {
		if results[i].Gateway == results[j].Gateway {
			return results[i].Local < results[j].Local
		}
		return results[i].Gateway < results[j].Gateway
	})
	return results
}

var addressTag = regexp.MustCompile(`DIAGADR(10|62|63)`)

// The questions, both answered only by a car: BMW's own, and the standard DoIP vehicle identification request
// (ISO 13400) that newer cars answer.
var (
	askBMW  = []byte{0, 0, 0, 0, 0, 0x11}
	askDoIP = []byte{0x02, 0xfd, 0, 1, 0, 0, 0, 0}
)

// isDoIPCar reports whether data is a DoIP vehicle announcement: version and its inverse, type 4, then VIN, address,
// EID, GID and the further-action byte (32 bytes), with or without the sync byte. Nothing in it is kept: the VIN is
// private.
func isDoIPCar(data []byte) bool {
	if len(data) < 8+32 || data[1] != ^data[0] || data[2] != 0 || data[3] != 4 {
		return false
	}
	n := binary.BigEndian.Uint32(data[4:])
	return (n == 32 || n == 33) && int(n) <= len(data)-8
}

// broadcast asks up to askTimes times, until something answers: the gateways and head units that answered BMW's
// question, and the devices that answered the DoIP one.
func broadcast(link enetLink) (gateways, heads, doip []string) {
	lc := net.ListenConfig{Control: func(_, _ string, c syscall.RawConn) error {
		var err error
		if e := c.Control(func(fd uintptr) {
			if err = beforeSocket(); err == nil {
				err = enableBroadcast(fd)
			}
		}); e != nil {
			return e
		}
		return err
	}}
	conn, err := lc.ListenPacket(context.Background(), "udp4", link.ip.String()+":0")
	if err != nil {
		return
	}
	defer conn.Close()
	seen := map[string]bool{}
	buf := make([]byte, 4096)
	listen := func(until time.Time) {
		_ = conn.SetReadDeadline(until)
		for {
			n, remote, err := conn.ReadFrom(buf)
			if err != nil {
				return
			}
			ip := remote.(*net.UDPAddr).AddrPort().Addr().Unmap()
			if !link.has(ip) {
				continue
			}
			if isDoIPCar(buf[:n]) {
				if !slices.Contains(doip, ip.String()) {
					doip = append(doip, ip.String())
				}
				continue
			}
			if n < 6 || buf[4] != 0 || buf[5] != 0x11 {
				continue
			}
			tag := addressTag.FindSubmatch(buf[6:n])
			if len(tag) != 2 || seen[ip.String()] {
				continue
			}
			seen[ip.String()] = true
			if string(tag[1]) == "10" {
				gateways = append(gateways, ip.String())
			} else {
				heads = append(heads, ip.String())
			}
		}
	}
	for try := 1; ; try++ {
		now := time.Now()
		// Also to every device on the wire: with a typed-in address and the wrong mask, the car doesn't know the first one.
		for _, ip := range []net.IP{link.broadcast().AsSlice(), net.IPv4bcast} {
			_, _ = conn.WriteTo(askBMW, &net.UDPAddr{IP: ip, Port: carPort})
			_, _ = conn.WriteTo(askDoIP, &net.UDPAddr{IP: ip, Port: doipPort})
		}
		listen(now.Add(askEvery))
		if try == askTimes || len(gateways)+len(heads)+len(doip) > 0 {
			listen(now.Add(askListen))
			return
		}
	}
}

// Where the questions go; tests use their own ports.
var carPort, doipPort = 6811, 13400

// Find car goes through these two; tests replace them.
var (
	dialCar = enetDial
	askCar  = broadcast
)

func enetDial(local, host, port string, limit time.Duration) (net.Conn, error) {
	link, err := linkTo(host)
	if err != nil {
		return nil, err
	}
	sameLink := func(text string) error {
		ip, err := carAddr(text)
		if err != nil {
			return err
		}
		if ip != link.ip && !link.has(ip) {
			return because("badaddress", errors.New(host+" and this device's address "+text+" are on different networks; choose Find car again or correct the IP"))
		}
		return nil
	}
	d := net.Dialer{Timeout: limit, Control: func(string, string, syscall.RawConn) error { return beforeSocket() }}
	if local != "" {
		if err := sameLink(local); err != nil {
			return nil, err
		}
		d.LocalAddr = &net.TCPAddr{IP: net.ParseIP(local)}
	}
	c, err := d.Dial("tcp4", net.JoinHostPort(host, port))
	if err != nil {
		return nil, err
	}
	// Limit legacy SSH and diagnostic operations to a directly attached ENET link.
	if err := sameLink(c.LocalAddr().(*net.TCPAddr).IP.String()); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

func readDID(local, gateway string, did uint16) ([]byte, error) {
	conn, err := enetDial(local, gateway, "6801", 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2500 * time.Millisecond))
	hi, lo := byte(did>>8), byte(did)
	if _, err = conn.Write([]byte{0, 0, 0, 5, 0, 1, 0xf4, 0x63, 0x22, hi, lo}); err != nil {
		return nil, err
	}
	var header [6]byte
	for i := 0; i < 32; i++ {
		if _, err = io.ReadFull(conn, header[:]); err != nil {
			return nil, err
		}
		n := binary.BigEndian.Uint32(header[:4])
		if n > 4096 {
			return nil, errors.New("oversized ENET identification response")
		}
		body := make([]byte, n)
		if _, err = io.ReadFull(conn, body); err != nil {
			return nil, err
		}
		switch binary.BigEndian.Uint16(header[4:]) {
		case 0x12:
			if _, err = conn.Write([]byte{0, 0, 0, 2, 0, 0x13, 0, 0xf4}); err != nil {
				return nil, err
			}
		case 1:
			if bytes.HasPrefix(body, []byte{0x63, 0xf4, 0x62, hi, lo}) {
				return body[5:], nil
			}
			if len(body) == 5 && bytes.HasPrefix(body, []byte{0x63, 0xf4, 0x7f, 0x22}) && body[4] != 0x78 {
				return nil, fmt.Errorf("DME gateway did not return head unit identification (NRC %02X)", body[4])
			}
		}
	}
	return nil, errors.New("no matching head unit identification response")
}

func headIP(local, gateway string) string {
	value, err := readDID(local, gateway, 0x172a)
	if err != nil {
		return ""
	}
	result := strings.Trim(string(value), "\x00 \r\n")
	if len(value) == 4 {
		result = net.IP(value).String()
	}
	// An adapter that translates addresses: the car then reports its own 169.254 address, which is not the one to use
	// from this side, so it doesn't count.
	link, err := linkTo(gateway)
	if err != nil {
		return ""
	}
	// On an adapter's own small 169.254 network the same goes for an address outside it.
	if mine, e := netip.ParseAddr(local); e == nil {
		if small, ok := adapterNet(mine, gateway); ok {
			link = small
		}
	}
	if ip, e := netip.ParseAddr(result); e == nil && link.has(ip) && ip.String() != gateway && ip.String() != local {
		return ip.String()
	}
	return ""
}

// mainHead is the main iDrive processor's own address. The car keeps it on a cable; a phone with Ethernet tethering or
// a Wi-Fi adapter gives the head unit another one (it runs a DHCP client).
const mainHead = "169.254.199.119"

// each runs try for every host, many at a time.
func each(hosts []string, try func(i int, host string)) {
	slots := make(chan struct{}, 128)
	var wg sync.WaitGroup
	for i, host := range hosts {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			try(i, host)
		})
	}
	wg.Wait()
}

// gatewaysByPort finds the gateway on port 6801 when nothing answered the search: an adapter can pass on connections but
// not broadcasts, and a firewall can stop the replies.
func gatewaysByPort(link enetLink) (gateways []string) {
	hosts := link.near()
	found := make([]bool, len(hosts))
	each(hosts, func(i int, host string) { found[i] = isGateway(link.ip.String(), host) })
	for i, host := range hosts {
		if found[i] {
			gateways = append(gateways, host)
		}
	}
	return gateways
}

// isGateway asks for the head unit's address as readDID does. A car's gateway repeats the question (type 2) or answers.
func isGateway(local, host string) bool {
	c, err := dialCar(local, host, "6801", time.Second)
	if err != nil {
		return false
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(2500 * time.Millisecond))
	if _, err := c.Write([]byte{0, 0, 0, 5, 0, 1, 0xf4, 0x63, 0x22, 0x17, 0x2a}); err != nil {
		return false
	}
	var header [6]byte
	if _, err := io.ReadFull(c, header[:]); err != nil {
		return false
	}
	n, kind := binary.BigEndian.Uint32(header[:4]), binary.BigEndian.Uint16(header[4:])
	return n >= 2 && n <= 4096 && (kind == 1 || kind == 2)
}

// sshHead finds the head unit by its SSH port, which answers once the user's SSH tool has opened it. Cars
// rarely tell Find car this address any other way. It looks at the head unit's two on a cable, else at every
// address near this device's, and at any head unit that answered the search.
func sshHead(link enetLink, gateways, heads []string, carHere bool) string {
	hosts := []string{mainHead, j5Address}
	if link.net != linkLocalNet {
		hosts = slices.DeleteFunc(link.near(), func(h string) bool { return slices.Contains(gateways, h) })
	}
	for _, h := range heads {
		if !slices.Contains(hosts, h) {
			hosts = append(hosts, h)
		}
	}
	// Once the car has answered, one missed try doesn't mean SSH is off: a head unit can leave the first one unanswered
	// for 4 seconds and take the next.
	waits := sshWaits
	if !carHere {
		waits = waits[:1]
	}
	answered := carHere
	carHere = carHere || link.net == linkLocalNet
	local := link.ip.String()
	find := func(hosts []string, carHere bool) string {
		rank := make([]int, len(hosts))
		for try, wait := range waits {
			if slices.Contains(rank, 2) || len(hosts) == 0 {
				break
			}
			if try > 0 {
				time.Sleep(askEvery)
			}
			rankSSH(local, hosts, carHere, wait, rank)
		}
		// Two with the same rank: the J5's port 6801 did not come through the adapter (a Wi-Fi adapter chose
		// .100 over .101). On every car seen the main processor has the higher address (.119 over .99, .101 over
		// .100, .116 over .20), and j5Refusal still stops a wrong guess before anything changes.
		for want := 2; want > 0; want-- {
			best := ""
			for i, host := range hosts {
				if rank[i] != want {
					continue
				}
				a, errA := netip.ParseAddr(host)
				b, errB := netip.ParseAddr(best)
				if best == "" || (errA == nil && errB == nil && a.Compare(b) > 0) {
					best = host
				}
			}
			if best != "" {
				return best
			}
		}
		return ""
	}
	head := find(hosts, carHere)
	small, ok := adapterNet(link.ip, gateways...)
	if !ok && !answered { // nothing answered the search: some adapters pass none on
		small, ok = smallNet(link.ip)
	}
	if head == "" && ok && link.net == linkLocalNet {
		// Not at the cable's addresses: the adapter's own few, and only SSH as old as the car's (its router answers too).
		head = find(slices.DeleteFunc(small.near(), func(h string) bool { return slices.Contains(gateways, h) || slices.Contains(hosts, h) }), false)
	}
	return head
}

// sshWaits: how long each try for the head unit's SSH port may take.
var sshWaits = []time.Duration{time.Second, 4 * time.Second, 4 * time.Second}

// rankSSH notes in rank which hosts answer on SSH: 2 the main processor, 1 the J5.
func rankSSH(local string, hosts []string, carHere bool, wait time.Duration, rank []int) {
	each(hosts, func(i int, host string) {
		if err := carSSHAnswers(local, host, carHere, wait); err != nil {
			if len(hosts) < 10 { // not a line for every address of a network
				logAction("Find car: SSH at %s: %v", host, err)
			}
			return
		}
		// Both of the head unit's processors answer SSH. The J5 also serves diagnostics on 6801, the main one doesn't.
		// A wrong guess is stopped by j5Refusal before anything changes.
		rank[i] = 2
		if host == j5Address {
			rank[i] = 1
		} else if c, err := dialCar(local, host, "6801", time.Second); err == nil {
			c.Close()
			rank[i] = 1
		}
	})
}

var sshVersion = regexp.MustCompile(`^SSH-[0-9.]+-OpenSSH_([0-9]+)\.`)

// carSSHAnswers: with nothing else from a car on this network (carHere false), it can be a home network. Then only SSH
// as old as the car's (OpenSSH 5) counts, not a router or a NAS.
func carSSHAnswers(local, host string, carHere bool, wait time.Duration) error {
	c, err := dialCar(local, host, "22", wait)
	if err != nil {
		return err
	}
	defer c.Close()
	if carHere {
		return nil
	}
	_ = c.SetDeadline(time.Now().Add(3 * time.Second))
	banner := make([]byte, 64)
	n, _ := io.ReadAtLeast(c, banner, len("SSH-2.0-OpenSSH_5.2"))
	m := sshVersion.FindSubmatch(banner[:n])
	if m == nil {
		return errNotCarSSH
	}
	if major, _ := strconv.Atoi(string(m[1])); major >= 7 {
		return errNotCarSSH
	}
	return nil
}

var errNotCarSSH = errors.New("not a car's SSH")

func checkGateway(local, gateway string) (string, error) {
	if head := headIP(local, gateway); head != "" {
		return head, nil
	}
	// Some units do not answer the head-unit-IP DID. Still require the
	// diagnostic TCP endpoint that the installed app will use.
	conn, err := enetDial(local, gateway, "6801", 2*time.Second)
	if err != nil {
		return "", err
	}
	_ = conn.Close()
	return "", nil
}
