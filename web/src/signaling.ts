/** Every signaling message. The types match server/signaling/messages.go. */

export type SessionSignal =
  | { description: RTCSessionDescriptionInit }
  | { candidate: RTCIceCandidateInit };

export type ClientMessage =
  | { type: "createRoom" }
  | { type: "rejoinRoom"; token: string }
  | { type: "leaveRoom" }
  | { type: "joinRoom"; roomId: string; password: string }
  | { type: "acceptGuest" }
  | { type: "rejectGuest" }
  | ({ type: "signal" } & SessionSignal);

export type JoinRejectedReason = "wrongCredentials" | "blocked" | "roomFull" | "declined";

/** Matches the error codes in server/signaling/messages.go. */
export type ServerErrorCode = "invalidMessage" | "notAllowed" | "rateLimited" | "serverError";

export type ServerMessage =
  | { type: "roomCreated"; roomId: string; password: string; token: string }
  | { type: "roomRejoined"; roomId: string; password: string }
  | { type: "rejoinRejected" }
  | { type: "replaced" }
  | { type: "joinRequested" }
  | { type: "joinAccepted" }
  | { type: "joinRejected"; reason: JoinRejectedReason }
  | ({ type: "signal" } & SessionSignal)
  | { type: "peerLeft" }
  | { type: "passwordChanged"; password: string }
  | { type: "roomExpired" }
  | { type: "error"; code: ServerErrorCode };

export interface SignalingEvents {
  onOpen(): void;
  onMessage(message: ServerMessage): void;
  onClosed(): void;
}

export class SignalingClient {
  private readonly socket: WebSocket;

  constructor(events: SignalingEvents) {
    const protocol = location.protocol === "https:" ? "wss:" : "ws:";
    this.socket = new WebSocket(`${protocol}//${location.host}/ws`);
    this.socket.addEventListener("open", () => events.onOpen());
    this.socket.addEventListener("message", (event) => events.onMessage(JSON.parse(event.data) as ServerMessage));
    this.socket.addEventListener("close", () => events.onClosed());
  }

  send(message: ClientMessage): void {
    if (this.socket.readyState === WebSocket.OPEN) {
      this.socket.send(JSON.stringify(message));
    }
  }

  close(): void {
    this.socket.close();
  }
}
