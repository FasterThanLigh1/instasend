package signaling

import (
	"net"
	"net/http"
	"net/netip"

	"instasend/server/room"
)

// ipv6NetworkBits covers the addresses one home or office usually controls.
const ipv6NetworkBits = 64

type client struct {
	// member changes when this connection takes over a room.
	member room.MemberID
	ip     string
}

// clientIP returns the key used to limit one client. IPv6 addresses share their network's key.
func clientIP(request *http.Request, header string) string {
	address := ""
	if header != "" {
		address = request.Header.Get(header)
	}
	if address == "" {
		host, _, err := net.SplitHostPort(request.RemoteAddr)
		if err != nil {
			return request.RemoteAddr
		}
		address = host
	}

	parsed, err := netip.ParseAddr(address)
	if err != nil {
		return address
	}
	parsed = parsed.Unmap().WithZone("")
	if parsed.Is4() {
		return parsed.String()
	}
	return netip.PrefixFrom(parsed, ipv6NetworkBits).Masked().String()
}
