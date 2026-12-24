package room

import (
	"errors"
	"regexp"
	"testing"
)

const (
	alice MemberID = 1
	bob   MemberID = 2
	carol MemberID = 3
)

func createRoom(t *testing.T, registry *Registry, host MemberID) Credentials {
	t.Helper()
	credentials, err := registry.Create(host)
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	return credentials
}

func joinRoom(t *testing.T, registry *Registry, guest MemberID, credentials Credentials) {
	t.Helper()
	if _, err := registry.Join(guest, credentials); err != nil {
		t.Fatalf("join room: %v", err)
	}
}

func expectError(t *testing.T, actual, expected error) {
	t.Helper()
	if !errors.Is(actual, expected) {
		t.Fatalf("got error %v, want %v", actual, expected)
	}
}

func TestCredentialsFormat(t *testing.T) {
	credentials := createRoom(t, NewRegistry(), alice)
	if !regexp.MustCompile(`^[0-9]{6}$`).MatchString(credentials.RoomID) {
		t.Errorf("unexpected room ID %q", credentials.RoomID)
	}
	if !regexp.MustCompile(`^[A-HJ-NP-Z2-9]{6}$`).MatchString(credentials.Password) {
		t.Errorf("unexpected password %q", credentials.Password)
	}
}

func TestCreateSkipsUsedID(t *testing.T) {
	registry := NewRegistry()
	ids := []string{"000001", "000001", "000002"}
	registry.generateID = func() (string, error) {
		next := ids[0]
		ids = ids[1:]
		return next, nil
	}
	createRoom(t, registry, alice)
	if second := createRoom(t, registry, bob); second.RoomID != "000002" {
		t.Fatalf("got room ID %s, want 000002", second.RoomID)
	}
}

func TestJoinWithWrongCredentials(t *testing.T) {
	registry := NewRegistry()
	credentials := createRoom(t, registry, alice)

	_, err := registry.Join(bob, Credentials{RoomID: credentials.RoomID, Password: "wrong"})
	expectError(t, err, ErrWrongCredentials)
	_, err = registry.Join(bob, Credentials{RoomID: "none", Password: credentials.Password})
	expectError(t, err, ErrWrongCredentials)
	_, err = registry.Join(alice, credentials)
	expectError(t, err, ErrWrongCredentials)
}

func TestFailedJoinKeepsOwnRoom(t *testing.T) {
	registry := NewRegistry()
	createRoom(t, registry, alice)
	bobCredentials := createRoom(t, registry, bob)

	_, err := registry.Join(bob, Credentials{RoomID: "none"})
	expectError(t, err, ErrWrongCredentials)
	joinRoom(t, registry, carol, bobCredentials)
}

func TestJoinClosesOwnRoom(t *testing.T) {
	registry := NewRegistry()
	aliceCredentials := createRoom(t, registry, alice)
	bobCredentials := createRoom(t, registry, bob)

	joinRoom(t, registry, bob, aliceCredentials)
	_, err := registry.Join(carol, bobCredentials)
	expectError(t, err, ErrWrongCredentials)
}

func TestThirdMemberIsRefused(t *testing.T) {
	registry := NewRegistry()
	credentials := createRoom(t, registry, alice)
	joinRoom(t, registry, bob, credentials)

	_, err := registry.Join(carol, credentials)
	expectError(t, err, ErrRoomFull)

	if guest, err := registry.Accept(alice); err != nil || guest != bob {
		t.Fatalf("accept returned %v, %v", guest, err)
	}
	_, err = registry.Join(carol, credentials)
	expectError(t, err, ErrRoomFull)
}

func TestPeerIsHiddenUntilAccepted(t *testing.T) {
	registry := NewRegistry()
	joinRoom(t, registry, bob, createRoom(t, registry, alice))

	_, err := registry.AcceptedPeer(bob)
	expectError(t, err, ErrNotAllowed)
	_, err = registry.Accept(bob)
	expectError(t, err, ErrNotAllowed)

	if _, err := registry.Accept(alice); err != nil {
		t.Fatal(err)
	}
	if peer, err := registry.AcceptedPeer(bob); err != nil || peer != alice {
		t.Fatalf("got peer %v, %v", peer, err)
	}
}

func TestRejectKeepsRoomOpen(t *testing.T) {
	registry := NewRegistry()
	credentials := createRoom(t, registry, alice)
	joinRoom(t, registry, bob, credentials)

	if guest, err := registry.Reject(alice); err != nil || guest != bob {
		t.Fatalf("reject returned %v, %v", guest, err)
	}
	joinRoom(t, registry, carol, credentials)
}

func TestLeave(t *testing.T) {
	registry := NewRegistry()
	credentials := createRoom(t, registry, alice)

	joinRoom(t, registry, bob, credentials)
	if peer, hadPeer := registry.Leave(bob); !hadPeer || peer != alice {
		t.Fatalf("waiting guest left: got %v, %v", peer, hadPeer)
	}
	joinRoom(t, registry, carol, credentials)
	if peer, hadPeer := registry.Leave(alice); !hadPeer || peer != carol {
		t.Fatalf("host left: got %v, %v", peer, hadPeer)
	}
	_, err := registry.Join(bob, credentials)
	expectError(t, err, ErrWrongCredentials)
	if _, hadPeer := registry.Leave(carol); hadPeer {
		t.Fatal("carol should no longer be in a room")
	}
}
