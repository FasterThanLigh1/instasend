// Package room pairs two members through a room ID and a one-time password.
// It knows nothing about connections, so it can be tested on its own.
package room

import (
	"cmp"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"sync"
	"time"
)

// Lifetime is how long a room stays open without an accepted guest.
const Lifetime = 10 * time.Minute

const (
	maxWrongAttemptsPerIP   = 5
	maxWrongAttemptsPerRoom = 20
)

const (
	idDigits       = 6
	idCount        = 1_000_000
	passwordLength = 6
	// passwordAlphabet leaves out I, O, 0 and 1 because they are easy to confuse.
	passwordAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	maxIDAttempts    = 100
)

var (
	ErrWrongCredentials = errors.New("wrong room ID or password")
	ErrBlocked          = errors.New("too many wrong passwords from this IP")
	ErrRoomFull         = errors.New("room already has a guest")
	ErrAlreadyInRoom    = errors.New("member is already in a room")
	ErrRoomNotFound     = errors.New("no room for this token")
	ErrDeviceGone       = errors.New("no such device on this network")
	ErrNotAllowed       = errors.New("action is not allowed right now")
	ErrNoFreeID         = errors.New("no free room ID")
)

// MemberID identifies one connected device.
type MemberID uint64

const noMember MemberID = 0

// Credentials are what the host shows and the guest types in.
type Credentials struct {
	RoomID   string
	Password string
}

// Device is what other people see of a device. It is empty for a guest without a room of its own.
type Device struct {
	RoomID string
	Type   string
}

// NearbyDevice is a device that others on its network can ask to connect to.
type NearbyDevice struct {
	Host   MemberID
	Device Device
}

// NearbyList holds every device that can be asked on one network, oldest first.
// A list with a higher revision is newer.
type NearbyList struct {
	Revision uint64
	Devices  []NearbyDevice
}

// JoinResult tells who must be notified after a join attempt.
type JoinResult struct {
	Host  MemberID
	Guest Device
	// AcceptedGuest is set when that guest was already asking for the room of whoever joins.
	// Both people chose each other, so they are paired right away.
	AcceptedGuest MemberID
	// NewPassword is set when wrong attempts made the room change its password.
	NewPassword string
}

// RejoinResult restores what the host was seeing.
type RejoinResult struct {
	Host         MemberID
	Credentials  Credentials
	GuestWaiting bool
	Guest        Device
}

// ExpiredRoom tells who must be notified. Guest is 0 when nobody was waiting.
type ExpiredRoom struct {
	Host  MemberID
	Guest MemberID
}

type room struct {
	credentials       Credentials
	token             string
	network           string
	deviceType        string
	host              MemberID
	hostAway          bool
	guest             MemberID
	guestDevice       Device
	accepted          bool
	createdAt         time.Time
	wrongAttempts     int
	wrongAttemptsByIP map[string]int
}

// Registry holds every open room in memory. It is safe for concurrent use.
type Registry struct {
	mutex        sync.Mutex
	roomsByID    map[string]*room
	roomsByToken map[string]*room
	roomByMember map[MemberID]*room
	// changedNetworks need a new nearby list.
	changedNetworks map[string]bool
	nearbyRevision  uint64
	generateID      func() (string, error)
	now             func() time.Time
}

// NewRegistry takes the clock, so tests can control expiry.
func NewRegistry(now func() time.Time) *Registry {
	return &Registry{
		roomsByID:       make(map[string]*room),
		roomsByToken:    make(map[string]*room),
		roomByMember:    make(map[MemberID]*room),
		changedNetworks: make(map[string]bool),
		generateID:      randomID,
		now:             now,
	}
}

// Create opens a room hosted by the member. The token lets only that host rejoin.
// Devices with the same network can see each other.
func (registry *Registry) Create(host MemberID, network, deviceType string) (credentials Credentials, token string, err error) {
	password, err := randomPassword()
	if err != nil {
		return Credentials{}, "", err
	}

	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	if registry.roomByMember[host] != nil {
		return Credentials{}, "", ErrAlreadyInRoom
	}
	roomID, err := registry.unusedID()
	if err != nil {
		return Credentials{}, "", err
	}
	created := &room{
		credentials:       Credentials{RoomID: roomID, Password: password},
		token:             rand.Text(),
		network:           network,
		deviceType:        deviceType,
		host:              host,
		createdAt:         registry.now(),
		wrongAttemptsByIP: make(map[string]int),
	}
	registry.roomsByID[roomID] = created
	registry.roomsByToken[created.token] = created
	registry.roomByMember[host] = created
	registry.markChanged(created)
	return created.credentials, created.token, nil
}

// Rejoin gives a room back to its host, who keeps the original MemberID.
// The caller is a new member without a room. The host may still look connected,
// because a dead connection is not always noticed. A phone can come back on another network.
func (registry *Registry) Rejoin(caller MemberID, network, token string) (RejoinResult, error) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	if registry.roomByMember[caller] != nil {
		return RejoinResult{}, ErrNotAllowed
	}
	hosted := registry.roomsByToken[token]
	if hosted == nil || hosted.accepted {
		return RejoinResult{}, ErrRoomNotFound
	}
	registry.markChanged(hosted)
	hosted.hostAway = false
	hosted.network = network
	registry.markChanged(hosted)
	return RejoinResult{
		Host:         hosted.host,
		Credentials:  hosted.credentials,
		GuestWaiting: hosted.guest != noMember,
		Guest:        hosted.guestDevice,
	}, nil
}

// Join asks to enter a room. On success the host must still accept,
// and the empty room the guest was hosting is closed.
func (registry *Registry) Join(guest MemberID, guestIP string, credentials Credentials) (JoinResult, error) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	ownRoom := registry.roomByMember[guest]
	if ownRoom != nil && (ownRoom.host != guest || ownRoom.guest != noMember) {
		return JoinResult{}, ErrNotAllowed
	}
	target := registry.roomsByID[credentials.RoomID]
	if target == nil || target == ownRoom {
		return JoinResult{}, ErrWrongCredentials
	}
	if target.wrongAttemptsByIP[guestIP] >= maxWrongAttemptsPerIP {
		return JoinResult{}, ErrBlocked
	}
	if !samePassword(target.credentials.Password, credentials.Password) {
		newPassword, err := target.recordWrongAttempt(guestIP)
		if err != nil {
			return JoinResult{}, err
		}
		return JoinResult{Host: target.host, NewPassword: newPassword}, ErrWrongCredentials
	}
	if target.guest != noMember {
		return JoinResult{}, ErrRoomFull
	}

	return registry.enter(guest, ownRoom, target), nil
}

// JoinNearby asks to enter the room of a device on the same network, without a password.
// The guest's own room tells which network and device it is.
func (registry *Registry) JoinNearby(guest MemberID, roomID string) (JoinResult, error) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	ownRoom := registry.roomByMember[guest]
	if ownRoom == nil || ownRoom.host != guest || ownRoom.accepted {
		return JoinResult{}, ErrNotAllowed
	}
	if ownRoom.guest != noMember {
		if ownRoom.guestDevice.RoomID != roomID {
			return JoinResult{}, ErrNotAllowed
		}
		ownRoom.accepted = true
		return JoinResult{Host: guest, Guest: ownRoom.guestDevice, AcceptedGuest: ownRoom.guest}, nil
	}
	target := registry.roomsByID[roomID]
	// One error for all of these, so nobody learns about devices on other networks.
	if target == nil || target == ownRoom || target.network != ownRoom.network || target.hostAway {
		return JoinResult{}, ErrDeviceGone
	}
	if target.guest != noMember {
		return JoinResult{}, ErrRoomFull
	}
	return registry.enter(guest, ownRoom, target), nil
}

// enter makes the guest wait in the target room. ownRoom is nil when the guest has none.
func (registry *Registry) enter(guest MemberID, ownRoom, target *room) JoinResult {
	if ownRoom != nil {
		target.guestDevice = ownRoom.device()
		registry.close(ownRoom)
	}
	target.guest = guest
	registry.roomByMember[guest] = target
	registry.markChanged(target)
	return JoinResult{Host: target.host, Guest: target.guestDevice}
}

// TakeNearbyLists returns the new list of every network that changed since the last call.
func (registry *Registry) TakeNearbyLists() []NearbyList {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	var lists []NearbyList
	for network := range registry.changedNetworks {
		registry.nearbyRevision++
		lists = append(lists, NearbyList{Revision: registry.nearbyRevision, Devices: registry.nearbyDevices(network)})
	}
	clear(registry.changedNetworks)
	return lists
}

func (registry *Registry) nearbyDevices(network string) []NearbyDevice {
	var available []*room
	for _, open := range registry.roomsByID {
		if open.network == network && !open.hostAway && open.guest == noMember {
			available = append(available, open)
		}
	}
	slices.SortFunc(available, func(first, second *room) int {
		return cmp.Or(
			first.createdAt.Compare(second.createdAt),
			cmp.Compare(first.credentials.RoomID, second.credentials.RoomID),
		)
	})
	devices := make([]NearbyDevice, len(available))
	for position, open := range available {
		devices[position] = NearbyDevice{Host: open.host, Device: open.device()}
	}
	return devices
}

func (registry *Registry) markChanged(changed *room) {
	registry.changedNetworks[changed.network] = true
}

// CloseExpired closes old rooms without an accepted guest.
// A guest who is waiting keeps the room open only while the host is present.
func (registry *Registry) CloseExpired() []ExpiredRoom {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	var expired []ExpiredRoom
	for _, open := range registry.roomsByID {
		isOld := registry.now().Sub(open.createdAt) >= Lifetime
		hostCanAnswer := open.guest != noMember && !open.hostAway
		if isOld && !open.accepted && !hostCanAnswer {
			expired = append(expired, ExpiredRoom{Host: open.host, Guest: open.guest})
			registry.close(open)
		}
	}
	return expired
}

// Accept lets the waiting guest in and returns that guest.
func (registry *Registry) Accept(host MemberID) (MemberID, error) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	hosted, err := registry.roomAwaitingAnswer(host)
	if err != nil {
		return noMember, err
	}
	hosted.accepted = true
	return hosted.guest, nil
}

// Reject turns the waiting guest away and keeps the room open.
func (registry *Registry) Reject(host MemberID) (MemberID, error) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	hosted, err := registry.roomAwaitingAnswer(host)
	if err != nil {
		return noMember, err
	}
	rejected := hosted.guest
	registry.removeGuest(hosted)
	return rejected, nil
}

// AcceptedPeer returns the other member, only after the host accepted.
func (registry *Registry) AcceptedPeer(member MemberID) (MemberID, error) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	current := registry.roomByMember[member]
	if current == nil || !current.accepted {
		return noMember, ErrNotAllowed
	}
	return current.other(member), nil
}

// Disconnect handles a lost connection. A host who has not accepted anyone can still
// come back with Rejoin, so the room stays open. Everyone else leaves.
func (registry *Registry) Disconnect(member MemberID) (peer MemberID, hadPeer bool) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	current := registry.roomByMember[member]
	if current != nil && current.host == member && !current.accepted {
		current.hostAway = true
		registry.markChanged(current)
		return noMember, false
	}
	return registry.leave(member)
}

// Leave removes the member and reports the other member, if there was one.
// A guest who leaves before being accepted does not close the room.
func (registry *Registry) Leave(member MemberID) (peer MemberID, hadPeer bool) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	return registry.leave(member)
}

func (registry *Registry) leave(member MemberID) (peer MemberID, hadPeer bool) {
	current := registry.roomByMember[member]
	if current == nil {
		return noMember, false
	}
	peer = current.other(member)

	if member == current.guest && !current.accepted {
		registry.removeGuest(current)
	} else {
		registry.close(current)
	}
	return peer, peer != noMember
}

func (registry *Registry) roomAwaitingAnswer(host MemberID) (*room, error) {
	hosted := registry.roomByMember[host]
	if hosted == nil || hosted.host != host || hosted.guest == noMember || hosted.accepted {
		return nil, ErrNotAllowed
	}
	return hosted, nil
}

func (registry *Registry) removeGuest(current *room) {
	delete(registry.roomByMember, current.guest)
	current.guest = noMember
	current.guestDevice = Device{}
	registry.markChanged(current)
}

func (registry *Registry) close(closing *room) {
	registry.markChanged(closing)
	delete(registry.roomsByID, closing.credentials.RoomID)
	delete(registry.roomsByToken, closing.token)
	delete(registry.roomByMember, closing.host)
	delete(registry.roomByMember, closing.guest)
}

func (registry *Registry) unusedID() (string, error) {
	for range maxIDAttempts {
		roomID, err := registry.generateID()
		if err != nil {
			return "", err
		}
		if registry.roomsByID[roomID] == nil {
			return roomID, nil
		}
	}
	return "", ErrNoFreeID
}

// recordWrongAttempt returns the new password when the room had too many wrong attempts.
// This does not depend on the IP, so it still works when IPs are forged.
func (current *room) recordWrongAttempt(guestIP string) (newPassword string, err error) {
	current.wrongAttemptsByIP[guestIP]++
	current.wrongAttempts++
	if current.wrongAttempts < maxWrongAttemptsPerRoom {
		return "", nil
	}
	newPassword, err = randomPassword()
	if err != nil {
		return "", err
	}
	current.credentials.Password = newPassword
	current.wrongAttempts = 0
	return newPassword, nil
}

func (current *room) device() Device {
	return Device{RoomID: current.credentials.RoomID, Type: current.deviceType}
}

func (current *room) other(member MemberID) MemberID {
	if member == current.host {
		return current.guest
	}
	return current.host
}

func samePassword(expected, actual string) bool {
	return subtle.ConstantTimeCompare([]byte(expected), []byte(actual)) == 1
}

func randomID() (string, error) {
	number, err := rand.Int(rand.Reader, big.NewInt(idCount))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%0*d", idDigits, number), nil
}

func randomPassword() (string, error) {
	password := make([]byte, passwordLength)
	for position := range password {
		index, err := rand.Int(rand.Reader, big.NewInt(int64(len(passwordAlphabet))))
		if err != nil {
			return "", err
		}
		password[position] = passwordAlphabet[index.Int64()]
	}
	return string(password), nil
}
