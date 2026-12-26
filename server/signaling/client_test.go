package signaling

import (
	"net/http"
	"testing"
)

func TestClientIP(t *testing.T) {
	tests := map[string]struct {
		remoteAddress, header, headerValue, want string
	}{
		"direct connection":          {"192.0.2.1:1234", "", "", "192.0.2.1"},
		"header is ignored when off": {"192.0.2.1:1234", "", "192.0.2.9", "192.0.2.1"},
		"trusted header":             {"10.0.0.1:1234", "Real-Ip", "192.0.2.9", "192.0.2.9"},
		"missing header":             {"10.0.0.1:1234", "Real-Ip", "", "10.0.0.1"},
		"IPv4 inside IPv6":           {"[::ffff:192.0.2.1]:1234", "", "", "192.0.2.1"},
		"IPv6 network":               {"[2001:db8:1:2:3:4:5:6]:1234", "", "", "2001:db8:1:2::/64"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			request := &http.Request{RemoteAddr: test.remoteAddress, Header: http.Header{}}
			request.Header.Set("Real-Ip", test.headerValue)
			if got := clientIP(request, test.header); got != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}

func TestClientNetwork(t *testing.T) {
	tests := map[string]struct {
		remoteAddress, header, headerValue, want string
	}{
		"public IPv4":       {"192.0.2.1:1234", "", "", "192.0.2.1"},
		"public IPv6":       {"[2001:db8:1:2:3:4:5:6]:1234", "", "", "2001:db8:1:2::/64"},
		"home network":      {"192.168.1.5:1234", "", "", localNetwork},
		"IPv4 inside IPv6":  {"[::ffff:192.168.1.5]:1234", "", "", localNetwork},
		"same computer":     {"[::1]:1234", "", "", localNetwork},
		"link-local":        {"[fe80::1%en0]:1234", "", "", localNetwork},
		"unique local IPv6": {"[fd00::1]:1234", "", "", localNetwork},
		"trusted header":    {"10.0.0.1:1234", "Real-Ip", "192.0.2.9", "192.0.2.9"},
		"missing header":    {"10.0.0.1:1234", "Real-Ip", "", ""},
		"invalid header":    {"10.0.0.1:1234", "Real-Ip", "unknown", ""},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			request := &http.Request{RemoteAddr: test.remoteAddress, Header: http.Header{}}
			request.Header.Set("Real-Ip", test.headerValue)
			if got := clientNetwork(request, test.header); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
