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
