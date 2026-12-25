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
