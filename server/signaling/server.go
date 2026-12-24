// Package signaling translates WebSocket messages into room actions.
package signaling

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"instasend/server/room"
)

const (
	maxMessageBytes = 32 * 1024
	writeTimeout    = 5 * time.Second
)

// Server handles the WebSocket endpoint.
type Server struct {
	rooms *room.Registry

	mutex       sync.Mutex
	lastMember  room.MemberID
	connections map[room.MemberID]*websocket.Conn
}

func NewServer() *Server {
	return &Server{
		rooms:       room.NewRegistry(),
		connections: make(map[room.MemberID]*websocket.Conn),
	}
}

func (server *Server) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	connection, err := websocket.Accept(writer, request, nil)
	if err != nil {
		log.Printf("accept WebSocket: %v", err)
		return
	}
	defer connection.CloseNow()
	connection.SetReadLimit(maxMessageBytes)

	member := server.register(connection)
	defer server.disconnect(member)

	server.readMessages(request.Context(), member, connection)
}

func (server *Server) readMessages(ctx context.Context, member room.MemberID, connection *websocket.Conn) {
	for {
		_, data, err := connection.Read(ctx)
		if err != nil {
			return // The client left, so there is nobody to report to.
		}
		message, err := parseClientMessage(data)
		if err != nil {
			server.sendError(member, err)
			connection.Close(websocket.StatusPolicyViolation, "invalid message")
			return
		}
		if err := server.handle(member, message); err != nil {
			server.sendError(member, err)
		}
	}
}

func (server *Server) handle(member room.MemberID, message clientMessage) error {
	switch message.Type {
	case typeCreateRoom:
		return server.createRoom(member)
	case typeJoinRoom:
		return server.joinRoom(member, room.Credentials{RoomID: message.RoomID, Password: message.Password})
	case typeAcceptGuest:
		return server.acceptGuest(member)
	case typeRejectGuest:
		return server.rejectGuest(member)
	case typeSignal:
		return server.forwardSignal(member, message)
	default:
		return errInvalidMessage
	}
}

func (server *Server) createRoom(member room.MemberID) error {
	credentials, err := server.rooms.Create(member)
	if err != nil {
		return err
	}
	server.send(member, serverMessage{Type: typeRoomCreated, RoomID: credentials.RoomID, Password: credentials.Password})
	return nil
}

func (server *Server) joinRoom(guest room.MemberID, credentials room.Credentials) error {
	host, err := server.rooms.Join(guest, credentials)
	switch {
	case errors.Is(err, room.ErrWrongCredentials):
		server.send(guest, joinRejected(reasonWrongCredentials))
		return nil
	case errors.Is(err, room.ErrRoomFull):
		server.send(guest, joinRejected(reasonRoomFull))
		return nil
	case err != nil:
		return err
	}
	server.send(host, serverMessage{Type: typeJoinRequested})
	return nil
}

func (server *Server) acceptGuest(host room.MemberID) error {
	guest, err := server.rooms.Accept(host)
	if err != nil {
		return err
	}
	server.send(guest, serverMessage{Type: typeJoinAccepted})
	return nil
}

func (server *Server) rejectGuest(host room.MemberID) error {
	guest, err := server.rooms.Reject(host)
	if err != nil {
		return err
	}
	server.send(guest, joinRejected(reasonDeclined))
	return nil
}

func (server *Server) forwardSignal(sender room.MemberID, message clientMessage) error {
	peer, err := server.rooms.AcceptedPeer(sender)
	if err != nil {
		return err
	}
	server.send(peer, serverMessage{Type: typeSignal, Description: message.Description, Candidate: message.Candidate})
	return nil
}

func (server *Server) register(connection *websocket.Conn) room.MemberID {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.lastMember++
	server.connections[server.lastMember] = connection
	return server.lastMember
}

func (server *Server) disconnect(member room.MemberID) {
	server.mutex.Lock()
	delete(server.connections, member)
	server.mutex.Unlock()

	if peer, hadPeer := server.rooms.Leave(member); hadPeer {
		server.send(peer, serverMessage{Type: typePeerLeft})
	}
}

// send drops the message when the member is gone: their own read loop cleans up.
func (server *Server) send(member room.MemberID, message serverMessage) {
	server.mutex.Lock()
	connection := server.connections[member]
	server.mutex.Unlock()
	if connection == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
	defer cancel()
	if err := wsjson.Write(ctx, connection, message); err != nil {
		log.Printf("send %s: %v", message.Type, err)
	}
}

func (server *Server) sendError(member room.MemberID, err error) {
	message := serverMessage{Type: typeError}
	switch {
	case errors.Is(err, errInvalidMessage):
		message.Code = codeInvalidMessage
		message.Message = "Trang web gửi dữ liệu không hợp lệ. Hãy tải lại trang."
	case errors.Is(err, room.ErrNotAllowed), errors.Is(err, room.ErrAlreadyInRoom):
		message.Code = codeNotAllowed
		message.Message = "Thao tác này không còn dùng được. Hãy lấy mã mới rồi thử lại."
	default:
		log.Printf("handle message: %v", err)
		message.Code = codeServerError
		message.Message = "Server gặp lỗi. Hãy thử lại sau ít phút."
	}
	server.send(member, message)
}

func joinRejected(reason string) serverMessage {
	messages := map[string]string{
		reasonWrongCredentials: "ID hoặc password không đúng. Kiểm tra lại mã trên máy kia.",
		reasonRoomFull:         "Máy kia đang kết nối với máy khác. Hãy lấy mã mới trên máy kia.",
		reasonDeclined:         "Máy kia đã từ chối kết nối.",
	}
	return serverMessage{Type: typeJoinRejected, Reason: reason, Message: messages[reason]}
}
