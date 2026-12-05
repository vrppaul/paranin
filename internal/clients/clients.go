// Package clients says who a client of the site is: the address a connection came from, and the block of addresses
// that counts as one client. The inbox counts letters by it and the SSH server connections, so the two count one
// client alike. It stands on nothing of ours.
package clients

import "net/netip"

// How much of an address names one client: an IPv4 address whole, an IPv6 one by its /64, the block one subscriber
// holds
const (
	ipv4ClientBits = 32
	ipv6ClientBits = 64
)

// AddressOf is the address of the client a connection came from, by its remote address, host and port, as a host is
// handed it; the unspecified address where it reads as none.
func AddressOf(remote string) netip.Addr {
	connected, err := netip.ParseAddrPort(remote)
	if err != nil {
		return netip.IPv6Unspecified()
	}
	return connected.Addr().Unmap()
}

// BlockOf is the block of addresses one client connects from; every address of no kind is one client.
func BlockOf(address netip.Addr) netip.Prefix {
	address = address.Unmap()
	bits := ipv6ClientBits
	if address.Is4() {
		bits = ipv4ClientBits
	}
	block, err := address.Prefix(bits)
	if err != nil {
		return netip.Prefix{}
	}
	return block
}
