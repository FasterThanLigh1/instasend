// Package room pairs two members through a room ID and a one-time password.
// It knows nothing about connections, so it can be tested on its own.
package room

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"sync"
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
	ErrRoomFull         = errors.New("room already has a guest")
	ErrAlreadyInRoom    = errors.New("member is already in a room")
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

type room struct {
	credentials Credentials
	host        MemberID
	guest       MemberID
	accepted    bool
}

// Registry holds every open room in memory. It is safe for concurrent use.
type Registry struct {
	mutex        sync.Mutex
	roomsByID    map[string]*room
	roomByMember map[MemberID]*room
	generateID   func() (string, error)
}

func NewRegistry() *Registry {
	return &Registry{
		roomsByID:    make(map[string]*room),
		roomByMember: make(map[MemberID]*room),
		generateID:   randomID,
	}
}

// Create opens a room hosted by the member.
func (registry *Registry) Create(host MemberID) (Credentials, error) {
	password, err := randomPassword()
	if err != nil {
		return Credentials{}, err
	}

	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	if registry.roomByMember[host] != nil {
		return Credentials{}, ErrAlreadyInRoom
	}
	roomID, err := registry.unusedID()
	if err != nil {
		return Credentials{}, err
	}
	created := &room{credentials: Credentials{RoomID: roomID, Password: password}, host: host}
	registry.roomsByID[roomID] = created
	registry.roomByMember[host] = created
	return created.credentials, nil
}

// Join asks to enter a room and returns the host who must accept.
// The empty room the guest was hosting is closed.
func (registry *Registry) Join(guest MemberID, credentials Credentials) (MemberID, error) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	ownRoom := registry.roomByMember[guest]
	if ownRoom != nil && (ownRoom.host != guest || ownRoom.guest != noMember) {
		return noMember, ErrNotAllowed
	}
	target := registry.roomsByID[credentials.RoomID]
	if target == nil || target == ownRoom || !samePassword(target.credentials.Password, credentials.Password) {
		return noMember, ErrWrongCredentials
	}
	if target.guest != noMember {
		return noMember, ErrRoomFull
	}

	if ownRoom != nil {
		registry.close(ownRoom)
	}
	target.guest = guest
	registry.roomByMember[guest] = target
	return target.host, nil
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
	hosted.guest = noMember
	delete(registry.roomByMember, rejected)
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

// Leave removes the member and reports the other member, if there was one.
// A guest who leaves before being accepted does not close the room.
func (registry *Registry) Leave(member MemberID) (peer MemberID, hadPeer bool) {
	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	current := registry.roomByMember[member]
	if current == nil {
		return noMember, false
	}
	peer = current.other(member)

	if member == current.guest && !current.accepted {
		current.guest = noMember
		delete(registry.roomByMember, member)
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

func (registry *Registry) close(closing *room) {
	delete(registry.roomsByID, closing.credentials.RoomID)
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
