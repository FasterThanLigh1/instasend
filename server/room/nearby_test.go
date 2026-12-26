package room

import (
	"slices"
	"testing"
	"time"
)

func createDevice(t *testing.T, registry *Registry, host MemberID, network, deviceType string) (Device, string) {
	t.Helper()
	credentials, token, err := registry.Create(host, network, deviceType)
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	return Device{RoomID: credentials.RoomID, Type: deviceType}, token
}

func joinNearby(t *testing.T, registry *Registry, guest MemberID, target Device) JoinResult {
	t.Helper()
	result, err := registry.JoinNearby(guest, target.RoomID)
	if err != nil {
		t.Fatalf("join nearby: %v", err)
	}
	return result
}

// expectNearby checks who is listed on a network, in order.
func expectNearby(t *testing.T, registry *Registry, network string, expected ...MemberID) {
	t.Helper()
	var hosts []MemberID
	for _, nearby := range registry.nearbyDevices(network) {
		hosts = append(hosts, nearby.Host)
	}
	if !slices.Equal(hosts, expected) {
		t.Fatalf("got hosts %v, want %v", hosts, expected)
	}
}

func TestNearbyListsOneNetworkOldestFirst(t *testing.T) {
	now := time.Now()
	registry := NewRegistry(func() time.Time { return now })
	for _, host := range []MemberID{carol, alice, bob} {
		createDevice(t, registry, host, office, "mac")
		now = now.Add(time.Second)
	}
	createDevice(t, registry, 4, home, "iphone")

	expectNearby(t, registry, office, carol, alice, bob)
	expectNearby(t, registry, home, 4)
}

func TestNearbyHidesBusyDevices(t *testing.T) {
	registry := NewRegistry(time.Now)
	target, _ := createDevice(t, registry, alice, office, "mac")
	createDevice(t, registry, bob, office, "iphone")

	joinNearby(t, registry, bob, target)
	expectNearby(t, registry, office)

	if _, err := registry.Reject(alice); err != nil {
		t.Fatal(err)
	}
	expectNearby(t, registry, office, alice)

	createDevice(t, registry, bob, office, "iphone")
	joinNearby(t, registry, bob, target)
	registry.Leave(bob)
	expectNearby(t, registry, office, alice)

	createDevice(t, registry, bob, office, "iphone")
	joinNearby(t, registry, bob, target)
	if _, err := registry.Accept(alice); err != nil {
		t.Fatal(err)
	}
	expectNearby(t, registry, office)
}

func TestNearbyHidesAbsentAndExpiredDevices(t *testing.T) {
	now := time.Now()
	registry := NewRegistry(func() time.Time { return now })
	_, token := createDevice(t, registry, alice, office, "mac")

	registry.Disconnect(alice)
	expectNearby(t, registry, office)
	if _, err := registry.Rejoin(carol, office, token); err != nil {
		t.Fatal(err)
	}
	expectNearby(t, registry, office, alice)

	now = now.Add(Lifetime)
	registry.CloseExpired()
	expectNearby(t, registry, office)
}

func TestRejoinMovesDeviceToNewNetwork(t *testing.T) {
	registry := NewRegistry(time.Now)
	_, token := createDevice(t, registry, alice, office, "iphone")
	registry.TakeNearbyLists()

	if _, err := registry.Rejoin(carol, home, token); err != nil {
		t.Fatal(err)
	}
	expectNearby(t, registry, office)
	expectNearby(t, registry, home, alice)
	if lists := registry.TakeNearbyLists(); len(lists) != 2 {
		t.Fatalf("got %d new lists, want one for each network", len(lists))
	}
}

func TestTakeNearbyListsReturnsOnlyChanges(t *testing.T) {
	registry := NewRegistry(time.Now)
	createDevice(t, registry, alice, office, "mac")
	first := registry.TakeNearbyLists()
	if len(first) != 1 || len(first[0].Devices) != 1 {
		t.Fatalf("got %+v, want one list with one device", first)
	}
	if unchanged := registry.TakeNearbyLists(); len(unchanged) != 0 {
		t.Fatalf("got %+v, want nothing", unchanged)
	}

	createDevice(t, registry, bob, office, "mac")
	second := registry.TakeNearbyLists()
	if len(second) != 1 || second[0].Revision <= first[0].Revision {
		t.Fatalf("got %+v, want one list newer than revision %d", second, first[0].Revision)
	}
}

func TestJoinNearbyTellsWhoIsAsking(t *testing.T) {
	registry := NewRegistry(time.Now)
	target, token := createDevice(t, registry, alice, office, "mac")
	guest, _ := createDevice(t, registry, bob, office, "iphone")

	if result := joinNearby(t, registry, bob, target); result != (JoinResult{Host: alice, Guest: guest}) {
		t.Fatalf("got %+v", result)
	}
	_, err := registry.AcceptedPeer(bob)
	expectError(t, err, ErrNotAllowed)

	registry.Disconnect(alice)
	rejoined, err := registry.Rejoin(carol, office, token)
	if err != nil || rejoined.Guest != guest {
		t.Fatalf("got %+v, %v, want guest %+v", rejoined, err, guest)
	}
	if accepted, err := registry.Accept(alice); err != nil || accepted != bob {
		t.Fatalf("accept returned %v, %v", accepted, err)
	}
}

func TestJoinWithCodeTellsWhoIsAsking(t *testing.T) {
	registry := NewRegistry(time.Now)
	credentials := createRoom(t, registry, alice)

	withoutRoom, err := registry.Join(bob, bobIP, credentials)
	if err != nil || withoutRoom.Guest != (Device{}) {
		t.Fatalf("got %+v, %v, want an unknown guest", withoutRoom, err)
	}
	registry.Leave(bob)

	guest, _ := createDevice(t, registry, carol, home, "android")
	withRoom, err := registry.Join(carol, carolIP, credentials)
	if err != nil || withRoom.Guest != guest {
		t.Fatalf("got %+v, %v, want guest %+v", withRoom, err, guest)
	}
}

func TestJoinNearbyDoesNotRevealOtherNetworks(t *testing.T) {
	registry := NewRegistry(time.Now)
	own, _ := createDevice(t, registry, alice, office, "mac")
	otherNetwork, _ := createDevice(t, registry, bob, home, "mac")
	absent, _ := createDevice(t, registry, carol, office, "mac")
	registry.Disconnect(carol)

	for name, roomID := range map[string]string{
		"missing":       "none",
		"own device":    own.RoomID,
		"other network": otherNetwork.RoomID,
		"absent":        absent.RoomID,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := registry.JoinNearby(alice, roomID)
			expectError(t, err, ErrDeviceGone)
		})
	}
	expectNearby(t, registry, office, alice)
}

func TestJoinNearbyRefusesBusyDevice(t *testing.T) {
	registry := NewRegistry(time.Now)
	target, _ := createDevice(t, registry, alice, office, "mac")
	createDevice(t, registry, bob, office, "mac")
	createDevice(t, registry, carol, office, "mac")
	joinNearby(t, registry, bob, target)

	_, err := registry.JoinNearby(carol, target.RoomID)
	expectError(t, err, ErrRoomFull)
	expectNearby(t, registry, office, carol)
}

func TestJoinNearbyNeedsOwnFreeRoom(t *testing.T) {
	registry := NewRegistry(time.Now)
	target, _ := createDevice(t, registry, alice, office, "mac")
	other, _ := createDevice(t, registry, carol, office, "mac")

	_, err := registry.JoinNearby(bob, target.RoomID)
	expectError(t, err, ErrNotAllowed)

	createDevice(t, registry, bob, office, "mac")
	joinNearby(t, registry, bob, target)
	_, err = registry.JoinNearby(bob, other.RoomID)
	expectError(t, err, ErrNotAllowed)
	_, err = registry.JoinNearby(alice, other.RoomID)
	expectError(t, err, ErrNotAllowed)

	if guest, err := registry.Accept(alice); err != nil || guest != bob {
		t.Fatalf("the waiting guest was lost: %v, %v", guest, err)
	}
}

func TestChoosingEachOtherAccepts(t *testing.T) {
	registry := NewRegistry(time.Now)
	aliceDevice, _ := createDevice(t, registry, alice, office, "mac")
	bobDevice, _ := createDevice(t, registry, bob, office, "iphone")

	joinNearby(t, registry, bob, aliceDevice)
	result := joinNearby(t, registry, alice, bobDevice)
	if result != (JoinResult{Host: alice, Guest: bobDevice, AcceptedGuest: bob}) {
		t.Fatalf("got %+v", result)
	}
	if peer, err := registry.AcceptedPeer(bob); err != nil || peer != alice {
		t.Fatalf("got peer %v, %v", peer, err)
	}
	_, err := registry.JoinNearby(alice, bobDevice.RoomID)
	expectError(t, err, ErrNotAllowed)
}
