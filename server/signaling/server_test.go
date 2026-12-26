package signaling

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"instasend/server/room"
)

const (
	testTimeout  = 5 * time.Second
	testIPHeader = "Test-Client-Ip"
)

type testClient struct {
	t          *testing.T
	connection *websocket.Conn
}

func startServer(t *testing.T) string {
	t.Helper()
	return startServerWith(t, NewServer("", time.Now))
}

func startServerWith(t *testing.T, server *Server) string {
	t.Helper()
	testServer := httptest.NewServer(server)
	t.Cleanup(testServer.Close)
	return testServer.URL
}

func connect(t *testing.T, url string) testClient {
	t.Helper()
	return connectFrom(t, url, "")
}

func connectFrom(t *testing.T, url, ip string) testClient {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	connection, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: http.Header{testIPHeader: {ip}}})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { connection.CloseNow() })
	return testClient{t: t, connection: connection}
}

func (client testClient) send(message any) {
	client.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	if err := wsjson.Write(ctx, client.connection, message); err != nil {
		client.t.Fatalf("send: %v", err)
	}
}

// expect returns the next message. It skips nearby lists, which can arrive at any time.
func (client testClient) expect(messageType string) serverMessage {
	client.t.Helper()
	message := client.read(messageType)
	for message.Type == typeNearbyDevices && messageType != typeNearbyDevices {
		message = client.read(messageType)
	}
	if message.Type != messageType {
		client.t.Fatalf("got %+v, want type %s", message, messageType)
	}
	return message
}

func (client testClient) read(expectedType string) serverMessage {
	client.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	var message serverMessage
	if err := wsjson.Read(ctx, client.connection, &message); err != nil {
		client.t.Fatalf("waiting for %s: %v", expectedType, err)
	}
	return message
}

func (client testClient) createRoom() serverMessage {
	client.t.Helper()
	client.send(clientMessage{Type: typeCreateRoom})
	return client.expect(typeRoomCreated)
}

func (client testClient) join(created serverMessage) {
	client.t.Helper()
	client.send(clientMessage{Type: typeJoinRoom, RoomID: created.RoomID, Password: created.Password})
}

func offer() clientMessage {
	return clientMessage{Type: typeSignal, Description: &sessionDescription{Type: "offer", SDP: "test"}}
}

func TestPairAndForwardSignals(t *testing.T) {
	url := startServer(t)
	host, guest := connect(t, url), connect(t, url)

	guest.join(host.createRoom())
	host.expect(typeJoinRequested)

	guest.send(offer())
	if message := guest.expect(typeError); message.Code != codeNotAllowed {
		t.Fatalf("signal before accept: got code %s", message.Code)
	}

	host.send(clientMessage{Type: typeAcceptGuest})
	guest.expect(typeJoinAccepted)
	host.send(offer())
	if message := guest.expect(typeSignal); message.Description == nil || message.Description.SDP != "test" {
		t.Fatalf("unexpected signal %+v", message)
	}
	guest.send(clientMessage{Type: typeSignal, Candidate: &iceCandidate{Candidate: "candidate"}})
	if message := host.expect(typeSignal); message.Candidate == nil {
		t.Fatalf("unexpected signal %+v", message)
	}
}

func TestJoinRejections(t *testing.T) {
	url := startServer(t)
	host, guest, third := connect(t, url), connect(t, url), connect(t, url)
	created := host.createRoom()

	guest.join(serverMessage{RoomID: created.RoomID, Password: "wrong"})
	if message := guest.expect(typeJoinRejected); message.Reason != reasonWrongCredentials {
		t.Fatalf("got reason %s", message.Reason)
	}
	guest.join(created)
	host.expect(typeJoinRequested)
	third.join(created)
	if message := third.expect(typeJoinRejected); message.Reason != reasonRoomFull {
		t.Fatalf("got reason %s", message.Reason)
	}
	host.send(clientMessage{Type: typeRejectGuest})
	if message := guest.expect(typeJoinRejected); message.Reason != reasonDeclined {
		t.Fatalf("got reason %s", message.Reason)
	}
	third.join(created)
	host.expect(typeJoinRequested)
}

func TestInvalidMessageOnlyAffectsItsSender(t *testing.T) {
	invalidMessages := map[string]any{
		"unknown type":        map[string]string{"type": "unknown"},
		"wrong field type":    map[string]any{"type": typeJoinRoom, "roomId": 1},
		"missing password":    map[string]string{"type": typeJoinRoom, "roomId": "123456"},
		"unknown device type": map[string]string{"type": typeCreateRoom, "deviceType": "<b>mac</b>"},
		"missing device":      map[string]string{"type": typeJoinNearby},
		"empty signal":        map[string]string{"type": typeSignal},
		"not a JSON object":   "text",
		"invalid offer type":  map[string]any{"type": typeSignal, "description": map[string]string{"type": "x", "sdp": "x"}},
	}
	for name, invalid := range invalidMessages {
		t.Run(name, func(t *testing.T) {
			url := startServer(t)
			host, guest, broken := connect(t, url), connect(t, url), connect(t, url)
			created := host.createRoom()

			broken.send(invalid)
			if message := broken.expect(typeError); message.Code != codeInvalidMessage {
				t.Fatalf("got code %s", message.Code)
			}
			guest.join(created)
			host.expect(typeJoinRequested)
		})
	}
}

func TestPeerIsToldWhenOtherLeaves(t *testing.T) {
	url := startServer(t)
	host, guest := connect(t, url), connect(t, url)
	guest.join(host.createRoom())
	host.expect(typeJoinRequested)
	host.send(clientMessage{Type: typeAcceptGuest})
	guest.expect(typeJoinAccepted)

	host.connection.CloseNow()
	guest.expect(typePeerLeft)
}

func (client testClient) expectClosed() {
	client.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	var err error
	for err == nil {
		_, _, err = client.connection.Read(ctx)
	}
	if websocket.CloseStatus(err) != websocket.StatusNormalClosure {
		client.t.Fatalf("connection was not closed normally: %v", err)
	}
}

func TestWrongPasswordsBlockAndThenChangePassword(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	url := startServerWith(t, NewServer(testIPHeader, time.Now))
	host := connectFrom(t, url, "192.0.2.1")
	created := host.createRoom()
	wrong := serverMessage{RoomID: created.RoomID, Password: "SECRET-GUESS"}

	for _, ip := range []string{"192.0.2.11", "192.0.2.12", "192.0.2.13", "192.0.2.14"} {
		guest := connectFrom(t, url, ip)
		for range 5 {
			guest.join(wrong)
			if message := guest.expect(typeJoinRejected); message.Reason != reasonWrongCredentials {
				t.Fatalf("got reason %s", message.Reason)
			}
		}
		guest.join(created)
		if message := guest.expect(typeJoinRejected); message.Reason != reasonBlocked {
			t.Fatalf("got reason %s, want blocked", message.Reason)
		}
	}

	changed := host.expect(typePasswordChanged)
	guest := connectFrom(t, url, "192.0.2.15")
	guest.join(serverMessage{RoomID: created.RoomID, Password: changed.Password})
	host.expect(typeJoinRequested)

	if strings.Contains(logs.String(), wrong.Password) || strings.Contains(logs.String(), created.Password) {
		t.Fatal("a password was logged")
	}
}

func TestRateLimitIsPerIP(t *testing.T) {
	url := startServerWith(t, NewServer(testIPHeader, time.Now))
	limited := connectFrom(t, url, "192.0.2.1")
	missing := serverMessage{RoomID: "none", Password: "none"}
	for range maxJoinsPerMinute {
		limited.join(missing)
		limited.expect(typeJoinRejected)
	}
	limited.join(missing)
	if message := limited.expect(typeError); message.Code != codeRateLimited {
		t.Fatalf("got code %s", message.Code)
	}

	other := connectFrom(t, url, "192.0.2.2")
	other.join(missing)
	other.expect(typeJoinRejected)
}

func TestRoomCreationIsRateLimited(t *testing.T) {
	url := startServer(t)
	for range maxCreatesPerMinute {
		connect(t, url).createRoom()
	}
	limited := connect(t, url)
	limited.send(clientMessage{Type: typeCreateRoom})
	if message := limited.expect(typeError); message.Code != codeRateLimited {
		t.Fatalf("got code %s", message.Code)
	}
}

func TestExpiredRoomIsClosed(t *testing.T) {
	var offset time.Duration
	server := NewServer("", func() time.Time { return time.Now().Add(offset) })
	host := connect(t, startServerWith(t, server))
	host.createRoom()

	offset = room.Lifetime
	server.closeExpiredRooms()
	host.expect(typeRoomExpired)
	host.expectClosed()
}

func TestFullServerRefusesNewConnections(t *testing.T) {
	server := NewServer("", time.Now)
	server.maxConnections = 1
	url := startServerWith(t, server)
	first := connect(t, url)
	first.createRoom()

	response, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("got status %d", response.StatusCode)
	}
	first.send(offer())
	first.expect(typeError)
}

func (client testClient) rejoin(created serverMessage) {
	client.t.Helper()
	client.send(clientMessage{Type: typeRejoinRoom, Token: created.Token})
}

// waitUntilHostIsAway waits for the server to notice the closed connection.
func waitUntilHostIsAway(t *testing.T, server *Server) {
	t.Helper()
	deadline := time.Now().Add(testTimeout)
	for time.Now().Before(deadline) {
		server.mutex.Lock()
		count := server.connectionCount
		server.mutex.Unlock()
		if count == 0 {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("the server did not notice the closed connection")
}

func TestHostRejoinsAfterGuestAsked(t *testing.T) {
	server := NewServer("", time.Now)
	url := startServerWith(t, server)
	host := connect(t, url)
	created := host.createRoom()
	host.connection.CloseNow()
	waitUntilHostIsAway(t, server)

	guest := connect(t, url)
	guest.join(created)
	// Messages from one client are handled in order, so this reply proves the join was handled.
	guest.send(offer())
	guest.expect(typeError)

	returned := connect(t, url)
	returned.rejoin(created)
	rejoined := returned.expect(typeRoomRejoined)
	if rejoined.RoomID != created.RoomID || rejoined.Password != created.Password {
		t.Fatalf("got %+v, want the original code", rejoined)
	}
	returned.expect(typeJoinRequested)
	returned.send(clientMessage{Type: typeAcceptGuest})
	guest.expect(typeJoinAccepted)
	returned.send(offer())
	guest.expect(typeSignal)
}

func TestNewConnectionReplacesOldOne(t *testing.T) {
	url := startServer(t)
	old := connect(t, url)
	created := old.createRoom()

	current := connect(t, url)
	current.rejoin(created)
	current.expect(typeRoomRejoined)
	old.expect(typeReplaced)
	old.expectClosed()

	guest := connect(t, url)
	guest.join(created)
	current.expect(typeJoinRequested)
}

func TestRejoinWithWrongTokenIsRejected(t *testing.T) {
	url := startServer(t)
	created := connect(t, url).createRoom()
	stranger := connect(t, url)
	stranger.rejoin(serverMessage{Token: created.Password})
	stranger.expect(typeRejoinRejected)
	stranger.createRoom()
}

func TestLeaveRoomCancelsTheCode(t *testing.T) {
	url := startServer(t)
	host, guest := connect(t, url), connect(t, url)
	created := host.createRoom()
	guest.join(created)
	host.expect(typeJoinRequested)

	host.send(clientMessage{Type: typeLeaveRoom})
	guest.expect(typePeerLeft)
	guest.join(created)
	if message := guest.expect(typeJoinRejected); message.Reason != reasonWrongCredentials {
		t.Fatalf("got reason %s", message.Reason)
	}
}

func TestWaitingGuestIsToldWhenAbsentHostExpires(t *testing.T) {
	var offset atomic.Int64
	server := NewServer("", func() time.Time { return time.Now().Add(time.Duration(offset.Load())) })
	url := startServerWith(t, server)
	host := connect(t, url)
	created := host.createRoom()
	host.connection.CloseNow()
	waitUntilHostIsAway(t, server)

	guest := connect(t, url)
	guest.join(created)
	// Messages from one client are handled in order, so this reply proves the join was handled.
	guest.send(offer())
	guest.expect(typeError)

	offset.Store(int64(room.Lifetime))
	server.closeExpiredRooms()
	guest.expect(typePeerLeft)
}

func TestConnectionsAreLimitedPerIP(t *testing.T) {
	server := NewServer(testIPHeader, time.Now)
	for range maxConnectionsPerIP {
		if !server.reserveConnection("192.0.2.1") {
			t.Fatal("refused within the limit")
		}
	}
	if server.reserveConnection("192.0.2.1") {
		t.Fatal("allowed over the limit")
	}
	if !server.reserveConnection("192.0.2.2") {
		t.Fatal("another IP was refused")
	}
	server.releaseConnection("192.0.2.1")
	if !server.reserveConnection("192.0.2.1") {
		t.Fatal("a closed connection still counts")
	}
}
