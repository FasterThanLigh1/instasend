package signaling

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"instasend/server/room"
)

const (
	officeIP = "192.0.2.1"
	homeIP   = "192.0.2.2"
)

func (client testClient) createDevice(deviceType string) serverMessage {
	client.t.Helper()
	client.send(clientMessage{Type: typeCreateRoom, DeviceType: deviceType})
	return client.expect(typeRoomCreated)
}

func (client testClient) joinNearby(target serverMessage) {
	client.t.Helper()
	client.send(clientMessage{Type: typeJoinNearby, RoomID: target.RoomID})
}

// waitForNearby reads lists until one matches. Older lists can arrive first.
func (client testClient) waitForNearby(expected ...device) {
	client.t.Helper()
	for {
		message := client.expect(typeNearbyDevices)
		if message.Devices == nil {
			client.t.Fatal("the list is missing, want an empty one")
		}
		if slices.Equal(message.Devices, expected) {
			return
		}
	}
}

func TestNearbyListFollowsDevices(t *testing.T) {
	url := startServer(t)
	mac, phone, third := connect(t, url), connect(t, url), connect(t, url)

	macRoom := mac.createDevice("mac")
	mac.waitForNearby()
	phoneRoom := phone.createDevice("iphone")
	macDevice, phoneDevice := device{macRoom.RoomID, "mac"}, device{phoneRoom.RoomID, "iphone"}
	mac.waitForNearby(phoneDevice)
	phone.waitForNearby(macDevice)

	thirdDevice := device{third.createDevice("").RoomID, deviceTypeOther}
	third.waitForNearby(macDevice, phoneDevice)
	mac.waitForNearby(phoneDevice, thirdDevice)

	phone.joinNearby(macRoom)
	third.waitForNearby()
	mac.expect(typeJoinRequested)
	mac.send(clientMessage{Type: typeRejectGuest})
	phone.expect(typeJoinRejected)
	third.waitForNearby(macDevice)

	mac.connection.CloseNow()
	third.waitForNearby()
}

func TestNearbyListDropsExpiredDevices(t *testing.T) {
	var offset atomic.Int64
	server := NewServer("", func() time.Time { return time.Now().Add(time.Duration(offset.Load())) })
	url := startServerWith(t, server)
	old, recent := connect(t, url), connect(t, url)
	old.createDevice("mac")
	offset.Store(int64(room.Lifetime / 2))
	recent.createDevice("mac")

	offset.Store(int64(room.Lifetime))
	server.closeExpiredRooms()
	recent.waitForNearby()
}

func TestNearbyListIsPerNetwork(t *testing.T) {
	url := startServerWith(t, NewServer(testIPHeader, time.Now))
	office, home := connectFrom(t, url, officeIP), connectFrom(t, url, homeIP)
	officeRoom := office.createDevice("mac")
	homeRoom := home.createDevice("iphone")
	home.waitForNearby()

	home.joinNearby(officeRoom)
	if message := home.expect(typeJoinRejected); message.Reason != reasonDeviceGone {
		t.Fatalf("got reason %s", message.Reason)
	}

	moved := connectFrom(t, url, officeIP)
	moved.rejoin(homeRoom)
	moved.expect(typeRoomRejoined)
	moved.waitForNearby(device{officeRoom.RoomID, "mac"})
	office.waitForNearby(device{homeRoom.RoomID, "iphone"})
}

func TestDevicesOnUnknownNetworksDoNotSeeEachOther(t *testing.T) {
	url := startServerWith(t, NewServer(testIPHeader, time.Now))
	first, second := connect(t, url), connect(t, url)
	firstRoom := first.createDevice("mac")
	second.createDevice("mac")
	second.waitForNearby()

	second.joinNearby(firstRoom)
	if message := second.expect(typeJoinRejected); message.Reason != reasonDeviceGone {
		t.Fatalf("got reason %s", message.Reason)
	}
	second.join(firstRoom)
	first.expect(typeJoinRequested)
}

func TestJoinNearbyShowsWhoIsAsking(t *testing.T) {
	url := startServer(t)
	host, guest, third := connect(t, url), connect(t, url), connect(t, url)
	hostRoom, guestRoom := host.createDevice("mac"), guest.createDevice("iphone")
	third.createDevice("windows")

	guest.joinNearby(hostRoom)
	asking := device{guestRoom.RoomID, "iphone"}
	if message := host.expect(typeJoinRequested); message.Guest == nil || *message.Guest != asking {
		t.Fatalf("got guest %+v, want %+v", message.Guest, asking)
	}
	third.joinNearby(hostRoom)
	if message := third.expect(typeJoinRejected); message.Reason != reasonRoomFull {
		t.Fatalf("got reason %s", message.Reason)
	}

	returned := connect(t, url)
	returned.rejoin(hostRoom)
	returned.expect(typeRoomRejoined)
	if message := returned.expect(typeJoinRequested); message.Guest == nil || *message.Guest != asking {
		t.Fatalf("got guest %+v after rejoining, want %+v", message.Guest, asking)
	}
	returned.send(clientMessage{Type: typeAcceptGuest})
	guest.expect(typeJoinAccepted)
}

func TestChoosingEachOtherConnects(t *testing.T) {
	url := startServer(t)
	first, second := connect(t, url), connect(t, url)
	firstRoom, secondRoom := first.createDevice("mac"), second.createDevice("iphone")

	second.joinNearby(firstRoom)
	first.expect(typeJoinRequested)
	first.joinNearby(secondRoom)
	second.expect(typeJoinAccepted)
	first.expect(typeGuestAccepted)
	first.send(offer())
	second.expect(typeSignal)
}

func TestCodesAndNearbyShareOneLimit(t *testing.T) {
	url := startServer(t)
	client := connect(t, url)
	client.createDevice("mac")
	missing := serverMessage{RoomID: "none", Password: "none"}
	for range maxJoinsPerMinute / 2 {
		client.join(missing)
		client.expect(typeJoinRejected)
		client.joinNearby(missing)
		client.expect(typeJoinRejected)
	}
	client.joinNearby(missing)
	if message := client.expect(typeError); message.Code != codeRateLimited {
		t.Fatalf("got code %s", message.Code)
	}
}
