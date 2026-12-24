package signaling

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const testTimeout = 5 * time.Second

type testClient struct {
	t          *testing.T
	connection *websocket.Conn
}

func startServer(t *testing.T) string {
	t.Helper()
	testServer := httptest.NewServer(NewServer())
	t.Cleanup(testServer.Close)
	return testServer.URL
}

func connect(t *testing.T, url string) testClient {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	connection, _, err := websocket.Dial(ctx, url, nil)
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

func (client testClient) expect(messageType string) serverMessage {
	client.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	var message serverMessage
	if err := wsjson.Read(ctx, client.connection, &message); err != nil {
		client.t.Fatalf("waiting for %s: %v", messageType, err)
	}
	if message.Type != messageType {
		client.t.Fatalf("got %+v, want type %s", message, messageType)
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
		"unknown type":       map[string]string{"type": "unknown"},
		"wrong field type":   map[string]any{"type": typeJoinRoom, "roomId": 1},
		"missing password":   map[string]string{"type": typeJoinRoom, "roomId": "123456"},
		"empty signal":       map[string]string{"type": typeSignal},
		"not a JSON object":  "text",
		"invalid offer type": map[string]any{"type": typeSignal, "description": map[string]string{"type": "x", "sdp": "x"}},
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
