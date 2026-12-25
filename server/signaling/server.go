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

	"instasend/server/ratelimit"
	"instasend/server/room"
)

const (
	maxMessageBytes     = 32 * 1024
	writeTimeout        = 5 * time.Second
	expiryInterval      = 30 * time.Second
	maxConnections      = 1000
	maxConnectionsPerIP = 100
	maxCreatesPerMinute = 30
	maxJoinsPerMinute   = 30
	maxRejoinsPerMinute = 60
)

var errRateLimited = errors.New("too many requests from this IP")

// Server handles the WebSocket endpoint.
type Server struct {
	rooms          *room.Registry
	creates        *ratelimit.Limiter
	joins          *ratelimit.Limiter
	rejoins        *ratelimit.Limiter
	clientIPHeader string
	maxConnections int

	mutex               sync.Mutex
	lastMember          room.MemberID
	connections         map[room.MemberID]*websocket.Conn
	connectionCount     int
	connectionCountByIP map[string]int
}

// NewServer reads the client IP from clientIPHeader, or from the connection when it is empty.
// The proxy in front of the server must overwrite that header, or clients can forge it.
func NewServer(clientIPHeader string, now func() time.Time) *Server {
	return &Server{
		rooms:               room.NewRegistry(now),
		creates:             ratelimit.New(maxCreatesPerMinute, now),
		joins:               ratelimit.New(maxJoinsPerMinute, now),
		rejoins:             ratelimit.New(maxRejoinsPerMinute, now),
		clientIPHeader:      clientIPHeader,
		maxConnections:      maxConnections,
		connections:         make(map[room.MemberID]*websocket.Conn),
		connectionCountByIP: make(map[string]int),
	}
}

// CloseExpiredRooms runs until the context ends.
func (server *Server) CloseExpiredRooms(ctx context.Context) {
	ticker := time.NewTicker(expiryInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			server.closeExpiredRooms()
		}
	}
}

func (server *Server) closeExpiredRooms() {
	for _, expired := range server.rooms.CloseExpired() {
		// One slow client must not delay the others.
		go server.expire(expired.Host)
		go server.send(expired.Guest, serverMessage{Type: typePeerLeft})
	}
}

func (server *Server) expire(host room.MemberID) {
	server.send(host, serverMessage{Type: typeRoomExpired})
	if connection := server.connectionOf(host); connection != nil {
		connection.Close(websocket.StatusNormalClosure, "room expired")
	}
}

func (server *Server) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	ip := clientIP(request, server.clientIPHeader)
	if !server.reserveConnection(ip) {
		http.Error(writer, "too many connections", http.StatusServiceUnavailable)
		return
	}
	defer server.releaseConnection(ip)

	connection, err := websocket.Accept(writer, request, nil)
	if err != nil {
		log.Printf("accept WebSocket: %v", err)
		return
	}
	defer connection.CloseNow()
	connection.SetReadLimit(maxMessageBytes)

	sender := &client{member: server.register(connection), ip: ip}
	defer server.disconnect(sender, connection)

	server.readMessages(request.Context(), sender, connection)
}

func (server *Server) readMessages(ctx context.Context, sender *client, connection *websocket.Conn) {
	for {
		_, data, err := connection.Read(ctx)
		if err != nil {
			return // The client left, so there is nobody to report to.
		}
		message, err := parseClientMessage(data)
		if err != nil {
			server.sendError(sender.member, err)
			connection.Close(websocket.StatusPolicyViolation, "invalid message")
			return
		}
		if err := server.handle(sender, connection, message); err != nil {
			server.sendError(sender.member, err)
		}
	}
}

func (server *Server) handle(sender *client, connection *websocket.Conn, message clientMessage) error {
	switch message.Type {
	case typeCreateRoom:
		return server.createRoom(sender)
	case typeJoinRoom:
		return server.joinRoom(sender, room.Credentials{RoomID: message.RoomID, Password: message.Password})
	case typeAcceptGuest:
		return server.acceptGuest(sender.member)
	case typeRejectGuest:
		return server.rejectGuest(sender.member)
	case typeRejoinRoom:
		return server.rejoinRoom(sender, connection, message.Token)
	case typeLeaveRoom:
		server.leaveRoom(sender.member)
		return nil
	case typeSignal:
		return server.forwardSignal(sender.member, message)
	default:
		return errInvalidMessage
	}
}

func (server *Server) createRoom(host *client) error {
	if !server.creates.Allow(host.ip) {
		return errRateLimited
	}
	credentials, token, err := server.rooms.Create(host.member)
	if err != nil {
		return err
	}
	server.send(host.member, serverMessage{
		Type:     typeRoomCreated,
		RoomID:   credentials.RoomID,
		Password: credentials.Password,
		Token:    token,
	})
	return nil
}

func (server *Server) rejoinRoom(sender *client, connection *websocket.Conn, token string) error {
	if !server.rejoins.Allow(sender.ip) {
		return errRateLimited
	}
	result, err := server.takeOverRoom(sender, connection, token)
	if errors.Is(err, room.ErrRoomNotFound) {
		server.send(sender.member, serverMessage{Type: typeRejoinRejected})
		return nil
	}
	if err != nil {
		return err
	}
	server.send(result.Host, serverMessage{
		Type:     typeRoomRejoined,
		RoomID:   result.Credentials.RoomID,
		Password: result.Credentials.Password,
	})
	if result.GuestWaiting {
		server.send(result.Host, serverMessage{Type: typeJoinRequested})
	}
	return nil
}

// takeOverRoom makes this the host's connection. It holds the mutex throughout, so an old
// connection that closes at the same moment cannot mark the returning host as away.
func (server *Server) takeOverRoom(sender *client, connection *websocket.Conn, token string) (room.RejoinResult, error) {
	server.mutex.Lock()
	defer server.mutex.Unlock()

	result, err := server.rooms.Rejoin(sender.member, token)
	if err != nil {
		return room.RejoinResult{}, err
	}
	if replaced := server.connections[result.Host]; replaced != nil {
		// The replaced connection is often dead, so do not wait for it.
		go closeReplaced(replaced)
	}
	delete(server.connections, sender.member)
	server.connections[result.Host] = connection
	sender.member = result.Host
	return result, nil
}

func closeReplaced(connection *websocket.Conn) {
	write(connection, serverMessage{Type: typeReplaced})
	connection.Close(websocket.StatusNormalClosure, "room is open elsewhere")
}

func (server *Server) leaveRoom(member room.MemberID) {
	if peer, hadPeer := server.rooms.Leave(member); hadPeer {
		server.send(peer, serverMessage{Type: typePeerLeft})
	}
}

func (server *Server) joinRoom(guest *client, credentials room.Credentials) error {
	if !server.joins.Allow(guest.ip) {
		return errRateLimited
	}
	result, err := server.rooms.Join(guest.member, guest.ip, credentials)
	if result.NewPassword != "" {
		server.send(result.Host, serverMessage{Type: typePasswordChanged, Password: result.NewPassword})
	}
	switch {
	case errors.Is(err, room.ErrWrongCredentials):
		server.send(guest.member, joinRejected(reasonWrongCredentials))
		return nil
	case errors.Is(err, room.ErrBlocked):
		server.send(guest.member, joinRejected(reasonBlocked))
		return nil
	case errors.Is(err, room.ErrRoomFull):
		server.send(guest.member, joinRejected(reasonRoomFull))
		return nil
	case err != nil:
		return err
	}
	server.send(result.Host, serverMessage{Type: typeJoinRequested})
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

func (server *Server) disconnect(sender *client, connection *websocket.Conn) {
	if peer, hadPeer := server.removeConnection(sender, connection); hadPeer {
		server.send(peer, serverMessage{Type: typePeerLeft})
	}
}

func (server *Server) removeConnection(sender *client, connection *websocket.Conn) (peer room.MemberID, hadPeer bool) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	if server.connections[sender.member] != connection {
		return 0, false // A newer connection took over this member.
	}
	delete(server.connections, sender.member)
	return server.rooms.Disconnect(sender.member)
}

func (server *Server) reserveConnection(ip string) bool {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	if server.connectionCount >= server.maxConnections || server.connectionCountByIP[ip] >= maxConnectionsPerIP {
		return false
	}
	server.connectionCount++
	server.connectionCountByIP[ip]++
	return true
}

func (server *Server) releaseConnection(ip string) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.connectionCount--
	server.connectionCountByIP[ip]--
	if server.connectionCountByIP[ip] == 0 {
		delete(server.connectionCountByIP, ip)
	}
}

// send drops the message when the member is gone: their own read loop cleans up.
func (server *Server) send(member room.MemberID, message serverMessage) {
	if connection := server.connectionOf(member); connection != nil {
		write(connection, message)
	}
}

func write(connection *websocket.Conn, message serverMessage) {
	ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
	defer cancel()
	if err := wsjson.Write(ctx, connection, message); err != nil {
		log.Printf("send %s: %v", message.Type, err)
	}
}

func (server *Server) connectionOf(member room.MemberID) *websocket.Conn {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	return server.connections[member]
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
	case errors.Is(err, errRateLimited):
		message.Code = codeRateLimited
		message.Message = "Có quá nhiều yêu cầu từ mạng này. Hãy thử lại sau một phút."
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
		reasonBlocked:          "Đã nhập sai quá nhiều lần. Nhờ người kia bấm Lấy mã mới, rồi nhập mã đó.",
		reasonRoomFull:         "Máy kia đang kết nối với máy khác. Hãy lấy mã mới trên máy kia.",
		reasonDeclined:         "Máy kia đã từ chối kết nối.",
	}
	return serverMessage{Type: typeJoinRejected, Reason: reason, Message: messages[reason]}
}
