package room

import (
	"errors"
	"regexp"
	"strconv"
	"testing"
	"time"
)

const (
	alice MemberID = 1
	bob   MemberID = 2
	carol MemberID = 3

	bobIP   = "192.0.2.2"
	carolIP = "192.0.2.3"

	office = "office"
	home   = "home"
)

func createRoom(t *testing.T, registry *Registry, host MemberID) Credentials {
	t.Helper()
	credentials, _, err := registry.Create(host, office, "mac")
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	return credentials
}

func joinRoom(t *testing.T, registry *Registry, guest MemberID, credentials Credentials) {
	t.Helper()
	if _, err := registry.Join(guest, bobIP, credentials); err != nil {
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
	credentials := createRoom(t, NewRegistry(time.Now), alice)
	if !regexp.MustCompile(`^[0-9]{6}$`).MatchString(credentials.RoomID) {
		t.Errorf("unexpected room ID %q", credentials.RoomID)
	}
	if !regexp.MustCompile(`^[A-HJ-NP-Z2-9]{6}$`).MatchString(credentials.Password) {
		t.Errorf("unexpected password %q", credentials.Password)
	}
}

func TestCreateSkipsUsedID(t *testing.T) {
	registry := NewRegistry(time.Now)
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
	registry := NewRegistry(time.Now)
	credentials := createRoom(t, registry, alice)

	_, err := registry.Join(bob, bobIP, Credentials{RoomID: credentials.RoomID, Password: "wrong"})
	expectError(t, err, ErrWrongCredentials)
	_, err = registry.Join(bob, bobIP, Credentials{RoomID: "none", Password: credentials.Password})
	expectError(t, err, ErrWrongCredentials)
	_, err = registry.Join(alice, "192.0.2.1", credentials)
	expectError(t, err, ErrWrongCredentials)
}

func TestFailedJoinKeepsOwnRoom(t *testing.T) {
	registry := NewRegistry(time.Now)
	createRoom(t, registry, alice)
	bobCredentials := createRoom(t, registry, bob)

	_, err := registry.Join(bob, bobIP, Credentials{RoomID: "none"})
	expectError(t, err, ErrWrongCredentials)
	joinRoom(t, registry, carol, bobCredentials)
}

func TestJoinClosesOwnRoom(t *testing.T) {
	registry := NewRegistry(time.Now)
	aliceCredentials := createRoom(t, registry, alice)
	bobCredentials := createRoom(t, registry, bob)

	joinRoom(t, registry, bob, aliceCredentials)
	_, err := registry.Join(carol, carolIP, bobCredentials)
	expectError(t, err, ErrWrongCredentials)
}

func TestThirdMemberIsRefused(t *testing.T) {
	registry := NewRegistry(time.Now)
	credentials := createRoom(t, registry, alice)
	joinRoom(t, registry, bob, credentials)

	_, err := registry.Join(carol, carolIP, credentials)
	expectError(t, err, ErrRoomFull)

	if guest, err := registry.Accept(alice); err != nil || guest != bob {
		t.Fatalf("accept returned %v, %v", guest, err)
	}
	_, err = registry.Join(carol, carolIP, credentials)
	expectError(t, err, ErrRoomFull)
}

func TestPeerIsHiddenUntilAccepted(t *testing.T) {
	registry := NewRegistry(time.Now)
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
	registry := NewRegistry(time.Now)
	credentials := createRoom(t, registry, alice)
	joinRoom(t, registry, bob, credentials)

	if guest, err := registry.Reject(alice); err != nil || guest != bob {
		t.Fatalf("reject returned %v, %v", guest, err)
	}
	joinRoom(t, registry, carol, credentials)
}

func TestLeave(t *testing.T) {
	registry := NewRegistry(time.Now)
	credentials := createRoom(t, registry, alice)

	joinRoom(t, registry, bob, credentials)
	if peer, hadPeer := registry.Leave(bob); !hadPeer || peer != alice {
		t.Fatalf("waiting guest left: got %v, %v", peer, hadPeer)
	}
	joinRoom(t, registry, carol, credentials)
	if peer, hadPeer := registry.Leave(alice); !hadPeer || peer != carol {
		t.Fatalf("host left: got %v, %v", peer, hadPeer)
	}
	_, err := registry.Join(bob, bobIP, credentials)
	expectError(t, err, ErrWrongCredentials)
	if _, hadPeer := registry.Leave(carol); hadPeer {
		t.Fatal("carol should no longer be in a room")
	}
}

func guessWrong(t *testing.T, registry *Registry, guest MemberID, ip, roomID string) JoinResult {
	t.Helper()
	result, err := registry.Join(guest, ip, Credentials{RoomID: roomID, Password: "wrong"})
	expectError(t, err, ErrWrongCredentials)
	return result
}

func TestIPIsBlockedAfterWrongAttempts(t *testing.T) {
	registry := NewRegistry(time.Now)
	credentials := createRoom(t, registry, alice)
	for range maxWrongAttemptsPerIP {
		guessWrong(t, registry, bob, bobIP, credentials.RoomID)
	}

	_, err := registry.Join(bob, bobIP, credentials)
	expectError(t, err, ErrBlocked)

	carolCredentials := createRoom(t, registry, carol)
	joinRoom(t, registry, bob, carolCredentials)
}

func TestOtherIPCanJoinWhenOneIsBlocked(t *testing.T) {
	registry := NewRegistry(time.Now)
	credentials := createRoom(t, registry, alice)
	for range maxWrongAttemptsPerIP {
		guessWrong(t, registry, bob, bobIP, credentials.RoomID)
	}
	if _, err := registry.Join(carol, carolIP, credentials); err != nil {
		t.Fatal(err)
	}
}

func TestPasswordChangesAfterWrongAttemptsFromManyIPs(t *testing.T) {
	registry := NewRegistry(time.Now)
	credentials := createRoom(t, registry, alice)
	for attempt := range maxWrongAttemptsPerRoom - 1 {
		if result := guessWrong(t, registry, bob, strconv.Itoa(attempt), credentials.RoomID); result.NewPassword != "" {
			t.Fatalf("password changed too early, at attempt %d", attempt+1)
		}
	}

	result := guessWrong(t, registry, bob, "last", credentials.RoomID)
	if result.Host != alice || result.NewPassword == "" || result.NewPassword == credentials.Password {
		t.Fatalf("unexpected result %+v", result)
	}
	_, err := registry.Join(carol, carolIP, credentials)
	expectError(t, err, ErrWrongCredentials)
	credentials.Password = result.NewPassword
	if _, err := registry.Join(carol, carolIP, credentials); err != nil {
		t.Fatal(err)
	}
}

func TestRoomExpiresOnlyWithoutGuest(t *testing.T) {
	now := time.Now()
	registry := NewRegistry(func() time.Time { return now })
	aliceCredentials := createRoom(t, registry, alice)
	joinRoom(t, registry, bob, aliceCredentials)
	carolCredentials := createRoom(t, registry, carol)

	now = now.Add(Lifetime - time.Second)
	if hosts := registry.CloseExpired(); len(hosts) != 0 {
		t.Fatalf("closed too early: %v", hosts)
	}
	now = now.Add(time.Second)
	if hosts := registry.CloseExpired(); len(hosts) != 1 || hosts[0].Host != carol {
		t.Fatalf("got expired hosts %v, want only carol", hosts)
	}
	_, err := registry.Join(4, bobIP, carolCredentials)
	expectError(t, err, ErrWrongCredentials)
	if _, err := registry.Accept(alice); err != nil {
		t.Fatalf("paired room was closed: %v", err)
	}
}

func createRoomWithToken(t *testing.T, registry *Registry, host MemberID) (Credentials, string) {
	t.Helper()
	credentials, token, err := registry.Create(host, office, "mac")
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	return credentials, token
}

func TestHostRejoinsAndFindsWaitingGuest(t *testing.T) {
	registry := NewRegistry(time.Now)
	credentials, token := createRoomWithToken(t, registry, alice)

	if _, hadPeer := registry.Disconnect(alice); hadPeer {
		t.Fatal("nobody should be told when a host without a guest disconnects")
	}
	joinRoom(t, registry, bob, credentials)

	result, err := registry.Rejoin(carol, office, token)
	if err != nil {
		t.Fatal(err)
	}
	if want := (RejoinResult{Host: alice, Credentials: credentials, GuestWaiting: true}); result != want {
		t.Fatalf("got %+v, want %+v", result, want)
	}
	if guest, err := registry.Accept(alice); err != nil || guest != bob {
		t.Fatalf("accept returned %v, %v", guest, err)
	}
}

func TestRejoinIsRefused(t *testing.T) {
	registry := NewRegistry(time.Now)
	credentials, token := createRoomWithToken(t, registry, alice)

	for _, wrongToken := range []string{"", "wrong", credentials.RoomID, credentials.Password} {
		_, err := registry.Rejoin(carol, office, wrongToken)
		expectError(t, err, ErrRoomNotFound)
	}

	joinRoom(t, registry, bob, credentials)
	_, err := registry.Rejoin(bob, office, token)
	expectError(t, err, ErrNotAllowed)

	if _, err := registry.Accept(alice); err != nil {
		t.Fatal(err)
	}
	_, err = registry.Rejoin(carol, office, token)
	expectError(t, err, ErrRoomNotFound)
}

func TestLeavingHostClosesRoomForGood(t *testing.T) {
	registry := NewRegistry(time.Now)
	credentials, token := createRoomWithToken(t, registry, alice)
	registry.Leave(alice)

	_, err := registry.Rejoin(carol, office, token)
	expectError(t, err, ErrRoomNotFound)
	_, err = registry.Join(bob, bobIP, credentials)
	expectError(t, err, ErrWrongCredentials)
}

func TestWaitingGuestKeepsRoomOnlyWhileHostIsPresent(t *testing.T) {
	now := time.Now()
	registry := NewRegistry(func() time.Time { return now })
	credentials, token := createRoomWithToken(t, registry, alice)
	joinRoom(t, registry, bob, credentials)

	now = now.Add(Lifetime)
	if expired := registry.CloseExpired(); len(expired) != 0 {
		t.Fatalf("closed while the host can answer: %v", expired)
	}
	registry.Disconnect(alice)
	expired := registry.CloseExpired()
	if len(expired) != 1 || expired[0] != (ExpiredRoom{Host: alice, Guest: bob}) {
		t.Fatalf("got %v", expired)
	}
	_, err := registry.Rejoin(carol, office, token)
	expectError(t, err, ErrRoomNotFound)
}

func TestRejoinDoesNotExtendLifetime(t *testing.T) {
	now := time.Now()
	registry := NewRegistry(func() time.Time { return now })
	_, token := createRoomWithToken(t, registry, alice)

	now = now.Add(Lifetime - time.Second)
	registry.Disconnect(alice)
	if _, err := registry.Rejoin(carol, office, token); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Second)
	if expired := registry.CloseExpired(); len(expired) != 1 {
		t.Fatalf("got %v, want one expired room", expired)
	}
}
