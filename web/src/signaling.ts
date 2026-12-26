/** Every signaling message. The types match server/signaling/messages.go. */

import type { DeviceType } from "./deviceType";

/** What other people see of a device. */
export interface Device {
  roomId: string;
  deviceType: DeviceType;
}

export type SessionSignal =
  | { description: RTCSessionDescriptionInit }
  | { candidate: RTCIceCandidateInit };

export type ClientMessage =
  | { type: "createRoom"; deviceType: DeviceType }
  | { type: "rejoinRoom"; token: string }
  | { type: "leaveRoom" }
  | { type: "joinRoom"; roomId: string; password: string }
  | { type: "joinNearby"; roomId: string }
  | { type: "acceptGuest" }
  | { type: "rejectGuest" }
  | ({ type: "signal" } & SessionSignal);

export type JoinRejectedReason = "wrongCredentials" | "blocked" | "roomFull" | "declined" | "deviceGone";

/** Matches the error codes in server/signaling/messages.go. */
export type ServerErrorCode = "invalidMessage" | "notAllowed" | "rateLimited" | "serverError";

export type ServerMessage =
  | { type: "roomCreated"; roomId: string; password: string; token: string }
  | { type: "roomRejoined"; roomId: string; password: string }
  | { type: "rejoinRejected" }
  | { type: "replaced" }
  | { type: "nearbyDevices"; revision: number; devices: Device[] }
  /** The guest is unknown when it asked before it had a code of its own. */
  | { type: "joinRequested"; guest?: Device }
  /** Both devices chose each other, so this one no longer has to accept. */
  | { type: "guestAccepted" }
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
