package clients

import (
	"net/netip"
	"testing"
)

// The clients a connection is tested from, and the port it connects from, which names no client
const (
	ipv4Client = "192.0.2.1"
	ipv6Client = "2001:db8:1:1::1"
	remotePort = 4711
)

// An address of the same IPv6 /64 as ipv6Client, one of another /64 of its /48, and one of another /48
const (
	sameBlockIPv6       = "2001:db8:1:1:ffff::2"
	sameAllocationIPv6  = "2001:db8:1:2::1"
	otherAllocationIPv6 = "2001:db8:2:1::1"
)

// An address names its client's block, an IPv4 address whole and an IPv6 one by its /64, and the allocation that
// holds it, an IPv4 /24 and an IPv6 /48: two addresses of one /64 are one client, and two /64s of one /48 one
// allocation.
func TestAnAddressNamesItsClientsBlockAndAllocation(test *testing.T) {
	cases := []struct {
		name       string
		address    string
		block      string
		allocation string
	}{
		{name: "IPv4", address: ipv4Client, block: "192.0.2.1/32", allocation: "192.0.2.0/24"},
		{name: "IPv4 written as IPv6", address: "::ffff:" + ipv4Client, block: "192.0.2.1/32", allocation: "192.0.2.0/24"},
		{name: "IPv6", address: ipv6Client, block: "2001:db8:1:1::/64", allocation: "2001:db8:1::/48"},
		{name: "another address of its /64", address: sameBlockIPv6, block: "2001:db8:1:1::/64", allocation: "2001:db8:1::/48"},
		{name: "another /64 of its /48", address: sameAllocationIPv6, block: "2001:db8:1:2::/64", allocation: "2001:db8:1::/48"},
		{name: "another /48", address: otherAllocationIPv6, block: "2001:db8:2:1::/64", allocation: "2001:db8:2::/48"},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			address := netip.MustParseAddr(testCase.address)
			block, allocation := BlockOf(address), AllocationOf(address)
			if block != netip.MustParsePrefix(testCase.block) || allocation != netip.MustParsePrefix(testCase.allocation) {
				test.Errorf("BlockOf, AllocationOf(%s) = %s, %s; want %s, %s", testCase.address, block, allocation,
					testCase.block, testCase.allocation)
			}
		})
	}
}

// A connection's remote address, its host and port, names the client it came from: an IPv4 address written as IPv6
// as IPv4, and an address that reads as none the unspecified one.
func TestARemoteAddressNamesItsClient(test *testing.T) {
	cases := []struct {
		name   string
		remote string
		want   netip.Addr
	}{
		{name: "IPv4", remote: netip.AddrPortFrom(netip.MustParseAddr(ipv4Client), remotePort).String(), want: netip.MustParseAddr(ipv4Client)},
		{name: "IPv6", remote: netip.AddrPortFrom(netip.MustParseAddr(ipv6Client), remotePort).String(), want: netip.MustParseAddr(ipv6Client)},
		{
			name: "IPv4 written as IPv6", remote: netip.AddrPortFrom(netip.MustParseAddr("::ffff:"+ipv4Client), remotePort).String(),
			want: netip.MustParseAddr(ipv4Client),
		},
		{name: "no port", remote: ipv4Client, want: netip.IPv6Unspecified()},
		{name: "no address", remote: "pipe", want: netip.IPv6Unspecified()},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got := AddressOf(testCase.remote); got != testCase.want {
				test.Errorf("AddressOf(%q) = %v, want %v", testCase.remote, got, testCase.want)
			}
		})
	}
}

// A terminal's HTTP client is told by the product its User-Agent opens with, in any case, and named as the list names
// it; a product that only begins like one, or a browser, is none.
func TestATerminalsClientIsToldByItsProduct(test *testing.T) {
	cases := []struct {
		name       string
		userAgent  string
		terminal   string
		isTerminal bool
	}{
		{name: "curl", userAgent: "curl/8.5.0", terminal: "curl", isTerminal: true},
		{name: "Wget in other letters", userAgent: "wget/1.21", terminal: "Wget", isTerminal: true},
		{name: "a product that begins like one", userAgent: "xhtml-checker/2.0", terminal: "", isTerminal: false},
		{name: "a browser", userAgent: "Mozilla/5.0 (X11; Linux x86_64)", terminal: "", isTerminal: false},
	}
	for _, testCase := range cases {
		test.Run(testCase.name, func(test *testing.T) {
			if got, isTerminal := TerminalOf(testCase.userAgent); got != testCase.terminal || isTerminal != testCase.isTerminal {
				test.Errorf("TerminalOf(%q) = %q, %t; want %q, %t", testCase.userAgent, got, isTerminal, testCase.terminal, testCase.isTerminal)
			}
		})
	}
}
