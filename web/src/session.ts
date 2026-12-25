import { PeerConnection, type PeerRole } from "./peer";
import { SignalingClient, type JoinRejectedReason, type ServerMessage } from "./signaling";
import type { ReceivedFiles } from "./transfer/receivedFiles";
import { FileReceiver, type IncomingFile } from "./transfer/receiver";
import { FileSender, type OutgoingFile } from "./transfer/sender";

export type EndReason = "serverUnreachable" | "roomExpired" | "peerLeft" | "cannotConnect" | "connectionLost";

export interface SessionEvents {
  onRoomCreated(roomId: string, password: string): void;
  onPasswordChanged(password: string): void;
  onJoinRequested(): void;
  onJoinRequestCancelled(): void;
  onJoinRejected(reason: JoinRejectedReason, message: string): void;
  onConnecting(): void;
  onConnected(): void;
  onOutgoingChange(outgoing: OutgoingFile): void;
  onIncomingChange(incoming: IncomingFile | null): void;
  onError(message: string): void;
  /** Called once. The session cannot be used afterwards. */
  onEnded(reason: EndReason): void;
}

/** One attempt to pair with another device, from getting a code to losing the connection. */
export class Session {
  private readonly signaling: SignalingClient;
  private peer: PeerConnection | null = null;
  private sender: FileSender | null = null;
  private receiver: FileReceiver | null = null;
  private waitingForHost = false;
  private connected = false;
  private ended = false;

  constructor(
    private readonly receivedFiles: ReceivedFiles,
    private readonly events: SessionEvents,
  ) {
    this.signaling = new SignalingClient({
      onOpen: () => this.signaling.send({ type: "createRoom" }),
      onMessage: (message) => this.handleMessage(message),
      onClosed: () => this.handleSignalingLost("serverUnreachable"),
    });
  }

  join(roomId: string, password: string): void {
    this.waitingForHost = true;
    this.signaling.send({ type: "joinRoom", roomId, password });
  }

  acceptGuest(): void {
    this.signaling.send({ type: "acceptGuest" });
    void this.connectPeer("host").start();
  }

  rejectGuest(): void {
    this.signaling.send({ type: "rejectGuest" });
  }

  sendFile(file: File): void {
    this.sender?.offer(file);
  }

  acceptFile(): void {
    this.receiver?.accept();
  }

  declineFile(): void {
    this.receiver?.decline();
  }

  close(): void {
    this.ended = true;
    this.peer?.close();
    this.signaling.close();
  }

  private handleMessage(message: ServerMessage): void {
    if (this.ended) return;
    switch (message.type) {
      case "roomCreated":
        this.events.onRoomCreated(message.roomId, message.password);
        break;
      case "joinRequested":
        this.events.onJoinRequested();
        break;
      case "joinRejected":
        this.waitingForHost = false;
        this.events.onJoinRejected(message.reason, message.message);
        break;
      case "joinAccepted":
        this.connectPeer("guest");
        break;
      case "signal":
        void this.peer?.receiveSignal(message);
        break;
      case "peerLeft":
        this.handlePeerLeft();
        break;
      case "passwordChanged":
        this.events.onPasswordChanged(message.password);
        break;
      case "roomExpired":
        this.end("roomExpired");
        break;
      case "error":
        this.waitingForHost = false;
        if (!this.connected) this.events.onError(message.message);
        break;
    }
  }

  private handlePeerLeft(): void {
    // A guest who leaves before being accepted does not end the host's session.
    if (this.peer === null && !this.waitingForHost) {
      this.events.onJoinRequestCancelled();
      return;
    }
    this.handleSignalingLost("peerLeft");
  }

  private connectPeer(role: PeerRole): PeerConnection {
    const peer = new PeerConnection(role, {
      onSignal: (signal) => this.signaling.send({ type: "signal", ...signal }),
      onConnected: () => {
        this.connected = true;
        this.events.onConnected();
      },
      onLost: (wasConnected) => this.end(wasConnected ? "connectionLost" : "cannotConnect"),
    });
    this.peer = peer;
    this.sender = new FileSender(peer.outgoing, this.events.onOutgoingChange);
    this.receiver = new FileReceiver(peer.incoming, this.receivedFiles, this.events.onIncomingChange);
    this.events.onConnecting();
    return peer;
  }

  /** Once the devices are connected directly, they no longer need the server. */
  private handleSignalingLost(reason: EndReason): void {
    if (!this.connected) this.end(reason);
  }

  private end(reason: EndReason): void {
    if (this.ended) return;
    this.close();
    this.events.onEnded(reason);
  }
}
