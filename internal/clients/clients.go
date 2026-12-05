// Package clients says who a client of the site is: the address a connection came from, the block of addresses that
// counts as one client, and the wider block one allocation of addresses holds, so a holder of many client blocks is
// counted too. The inbox counts letters by it and the SSH server connections, so the two count clients alike. It
// stands on nothing of ours.
package clients

import "net/netip"

// How much of an address names one client: an IPv4 address whole, an IPv6 one by its /64, the block one subscriber
// holds
const (
	ipv4ClientBits = 32
	ipv6ClientBits = 64
)

// How much of an address names one allocation: an IPv4 /24, the smallest block routed on the internet, and an IPv6
// /48, the block one site is handed, which holds 65,536 client blocks
const (
	ipv4AllocationBits = 24
	ipv6AllocationBits = 48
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
//
//wrapper:names a client's block, which blockOf's sizes alone do not
func BlockOf(address netip.Addr) netip.Prefix {
	return blockOf(address, ipv4ClientBits, ipv6ClientBits)
}

// AllocationOf is the block of addresses one allocation holds, which holds the client's block; every address of no
// kind is one allocation.
//
//wrapper:names an allocation, which blockOf's sizes alone do not
func AllocationOf(address netip.Addr) netip.Prefix {
	return blockOf(address, ipv4AllocationBits, ipv6AllocationBits)
}

// blockOf is the block of the size its kind of address takes that holds the address; none for an address of no kind.
func blockOf(address netip.Addr, ipv4Bits, ipv6Bits int) netip.Prefix {
	address = address.Unmap()
	bits := ipv6Bits
	if address.Is4() {
		bits = ipv4Bits
	}
	block, err := address.Prefix(bits)
	if err != nil {
		return netip.Prefix{}
	}
	return block
}
