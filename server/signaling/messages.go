package signaling

import (
	"encoding/json"
	"errors"
	"slices"
)

// Message types match web/src/signaling.ts.
const (
	typeCreateRoom  = "createRoom"
	typeJoinRoom    = "joinRoom"
	typeJoinNearby  = "joinNearby"
	typeAcceptGuest = "acceptGuest"
	typeRejectGuest = "rejectGuest"
	typeSignal      = "signal"
	typeRejoinRoom  = "rejoinRoom"
	typeLeaveRoom   = "leaveRoom"

	typeRoomCreated     = "roomCreated"
	typeRoomRejoined    = "roomRejoined"
	typeRejoinRejected  = "rejoinRejected"
	typeReplaced        = "replaced"
	typeNearbyDevices   = "nearbyDevices"
	typeJoinRequested   = "joinRequested"
	typeGuestAccepted   = "guestAccepted"
	typeJoinAccepted    = "joinAccepted"
	typeJoinRejected    = "joinRejected"
	typePeerLeft        = "peerLeft"
	typePasswordChanged = "passwordChanged"
	typeRoomExpired     = "roomExpired"
	typeError           = "error"
)

// Reasons for joinRejected.
const (
	reasonWrongCredentials = "wrongCredentials"
	reasonBlocked          = "blocked"
	reasonRoomFull         = "roomFull"
	reasonDeclined         = "declined"
	reasonDeviceGone       = "deviceGone"
)

const deviceTypeOther = "other"

// deviceTypes are the only values other devices are shown, so nobody can put their own text there.
var deviceTypes = []string{"iphone", "ipad", "android", "mac", "windows", "linux", deviceTypeOther}

// Codes for error. The page turns them, and the reasons above, into text in the user's language.
const (
	codeInvalidMessage = "invalidMessage"
	codeNotAllowed     = "notAllowed"
	codeRateLimited    = "rateLimited"
	codeServerError    = "serverError"
)

type clientMessage struct {
	Type        string              `json:"type"`
	RoomID      string              `json:"roomId"`
	Password    string              `json:"password"`
	Token       string              `json:"token"`
	DeviceType  string              `json:"deviceType"`
	Description *sessionDescription `json:"description"`
	Candidate   *iceCandidate       `json:"candidate"`
}

type device struct {
	RoomID     string `json:"roomId"`
	DeviceType string `json:"deviceType"`
}

type sessionDescription struct {
	Type string `json:"type"`
	SDP  string `json:"sdp"`
}

type iceCandidate struct {
	Candidate        string  `json:"candidate"`
	SDPMid           *string `json:"sdpMid"`
	SDPMLineIndex    *uint16 `json:"sdpMLineIndex"`
	UsernameFragment *string `json:"usernameFragment"`
}

type serverMessage struct {
	Type     string  `json:"type"`
	RoomID   string  `json:"roomId,omitempty"`
	Password string  `json:"password,omitempty"`
	Token    string  `json:"token,omitempty"`
	Reason   string  `json:"reason,omitempty"`
	Code     string  `json:"code,omitempty"`
	Guest    *device `json:"guest,omitempty"`
	Revision uint64  `json:"revision,omitempty"`
	// Devices can be an empty list, which the page must still receive.
	Devices     []device            `json:"devices,omitzero"`
	Description *sessionDescription `json:"description,omitempty"`
	Candidate   *iceCandidate       `json:"candidate,omitempty"`
}

var errInvalidMessage = errors.New("invalid message")

func parseClientMessage(data []byte) (clientMessage, error) {
	var message clientMessage
	if err := json.Unmarshal(data, &message); err != nil {
		return clientMessage{}, errInvalidMessage
	}
	if !message.isValid() {
		return clientMessage{}, errInvalidMessage
	}
	return message, nil
}

func (message clientMessage) isValid() bool {
	switch message.Type {
	case typeCreateRoom:
		// A page from before device types were added sends none.
		return message.DeviceType == "" || slices.Contains(deviceTypes, message.DeviceType)
	case typeAcceptGuest, typeRejectGuest, typeLeaveRoom:
		return true
	case typeRejoinRoom:
		return message.Token != ""
	case typeJoinRoom:
		return message.RoomID != "" && message.Password != ""
	case typeJoinNearby:
		return message.RoomID != ""
	case typeSignal:
		hasDescription := message.Description != nil
		hasCandidate := message.Candidate != nil
		return hasDescription != hasCandidate && (!hasDescription || message.Description.isValid())
	default:
		return false
	}
}

func (description sessionDescription) isValid() bool {
	return (description.Type == "offer" || description.Type == "answer") && description.SDP != ""
}
