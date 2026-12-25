package signaling

import (
	"encoding/json"
	"errors"
)

// Message types match web/src/signaling.ts.
const (
	typeCreateRoom  = "createRoom"
	typeJoinRoom    = "joinRoom"
	typeAcceptGuest = "acceptGuest"
	typeRejectGuest = "rejectGuest"
	typeSignal      = "signal"
	typeRejoinRoom  = "rejoinRoom"
	typeLeaveRoom   = "leaveRoom"

	typeRoomCreated     = "roomCreated"
	typeRoomRejoined    = "roomRejoined"
	typeRejoinRejected  = "rejoinRejected"
	typeReplaced        = "replaced"
	typeJoinRequested   = "joinRequested"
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
)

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
	Description *sessionDescription `json:"description"`
	Candidate   *iceCandidate       `json:"candidate"`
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
	Type        string              `json:"type"`
	RoomID      string              `json:"roomId,omitempty"`
	Password    string              `json:"password,omitempty"`
	Token       string              `json:"token,omitempty"`
	Reason      string              `json:"reason,omitempty"`
	Code        string              `json:"code,omitempty"`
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
	case typeCreateRoom, typeAcceptGuest, typeRejectGuest, typeLeaveRoom:
		return true
	case typeRejoinRoom:
		return message.Token != ""
	case typeJoinRoom:
		return message.RoomID != "" && message.Password != ""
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
