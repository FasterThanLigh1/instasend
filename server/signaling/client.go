package signaling

import (
	"net"
	"net/http"
	"net/netip"

	"instasend/server/room"
)

// ipv6NetworkBits covers the addresses one home or office usually controls.
const ipv6NetworkBits = 64

// localNetwork is shared by devices that reach the server without leaving their own network.
const localNetwork = "local"

type client struct {
	// member changes when this connection takes over a room.
	member room.MemberID
	ip     string
	// network groups the devices that can see each other.
	network string
}

// clientIP returns the key used to limit one client. IPv6 addresses share their network's key.
func clientIP(request *http.Request, header string) string {
	address := ""
	if header != "" {
		address = request.Header.Get(header)
	}
	if address == "" {
		address = connectionIP(request)
	}
	parsed, err := parseIP(address)
	if err != nil {
		return address
	}
	return networkPrefix(parsed)
}

// clientNetwork returns the key shared by devices on the same network, or "" when it is unknown.
// It never falls back to the connection's IP: behind a proxy that would group strangers.
func clientNetwork(request *http.Request, header string) string {
	address := connectionIP(request)
	if header != "" {
		address = request.Header.Get(header)
	}
	parsed, err := parseIP(address)
	if err != nil {
		return ""
	}
	if parsed.IsPrivate() || parsed.IsLoopback() || parsed.IsLinkLocalUnicast() {
		return localNetwork
	}
	return networkPrefix(parsed)
}

func connectionIP(request *http.Request) string {
	host, _, err := net.SplitHostPort(request.RemoteAddr)
	if err != nil {
		return request.RemoteAddr
	}
	return host
}

func parseIP(address string) (netip.Addr, error) {
	parsed, err := netip.ParseAddr(address)
	return parsed.Unmap().WithZone(""), err
}

func networkPrefix(address netip.Addr) string {
	if address.Is4() {
		return address.String()
	}
	return netip.PrefixFrom(address, ipv6NetworkBits).Masked().String()
}
