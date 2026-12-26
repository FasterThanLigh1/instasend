import type { DeviceType } from "./deviceType";
import { PeerConnection, type PeerRole } from "./peer";
import { RoomSignaling } from "./roomSignaling";
import type { Device, JoinRejectedReason, ServerErrorCode, ServerMessage } from "./signaling";
import type { ReceivedFiles } from "./transfer/receivedFiles";
import { FileReceiver, type IncomingFile } from "./transfer/receiver";
import { FileSender, type OutgoingFile } from "./transfer/sender";

export type EndReason =
  | "serverUnreachable"
  | "roomExpired"
  | "openInOtherTab"
  | "peerLeft"
  | "cannotConnect"
  | "connectionLost";

export interface SessionEvents {
  /** The code can be used. It is the same code as before after a dropped connection. */
  onRoomReady(roomId: string, password: string): void;
  /** The old code stopped working. A new one follows. */
  onCodeLost(): void;
  onReconnecting(): void;
  onPasswordChanged(password: string): void;
  onNearbyChange(devices: Device[]): void;
  /** The guest is null when nothing is known about it. */
  onJoinRequested(guest: Device | null): void;
  onJoinRequestCancelled(): void;
  onJoinRejected(reason: JoinRejectedReason): void;
  onConnecting(): void;
  onConnected(): void;
  onOutgoingChange(outgoing: OutgoingFile): void;
  onIncomingChange(incoming: IncomingFile | null): void;
  onError(code: ServerErrorCode): void;
  /** Called once. The session cannot be used afterwards. */
  onEnded(reason: EndReason): void;
}

/** One attempt to pair with another device, from getting a code to losing the connection. */
export class Session {
  private readonly signaling: RoomSignaling;
  private peer: PeerConnection | null = null;
  private sender: FileSender | null = null;
  private receiver: FileReceiver | null = null;
  private waitingForHost = false;
  private guestIsAsking = false;
  /** Lists can arrive out of order. Older ones are ignored. */
  private nearbyRevision = 0;
  private connected = false;
  private ended = false;

  constructor(
    deviceType: DeviceType,
    private readonly receivedFiles: ReceivedFiles,
    private readonly events: SessionEvents,
  ) {
    this.signaling = new RoomSignaling(deviceType, {
      onMessage: (message) => this.handleMessage(message),
      onReconnecting: () => this.events.onReconnecting(),
      onLost: () => this.handleSignalingLost("serverUnreachable"),
    });
  }

  join(roomId: string, password: string): void {
    this.startWaiting();
    this.signaling.send({ type: "joinRoom", roomId, password });
  }

  joinNearby(roomId: string): void {
    this.startWaiting();
    this.signaling.send({ type: "joinNearby", roomId });
  }

  acceptGuest(): void {
    this.signaling.send({ type: "acceptGuest" });
    this.connectToGuest();
  }

  rejectGuest(): void {
    this.guestIsAsking = false;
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

  /** Makes the current code stop working, then closes. */
  leave(): void {
    this.signaling.leaveRoom();
    this.close();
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
      case "roomRejoined":
        // The server may have restarted, and then it counts from the start again.
        this.nearbyRevision = 0;
        this.events.onRoomReady(message.roomId, message.password);
        break;
      case "rejoinRejected":
        this.events.onCodeLost();
        break;
      case "replaced":
        this.end("openInOtherTab");
        break;
      case "nearbyDevices":
        if (message.revision < this.nearbyRevision) return;
        this.nearbyRevision = message.revision;
        this.events.onNearbyChange(message.devices);
        break;
      case "joinRequested":
        this.handleJoinRequested(message.guest ?? null);
        break;
      case "guestAccepted":
        // The person may have pressed Accept just before.
        if (!this.peer) this.connectToGuest();
        break;
      case "joinRejected":
        // A declined guest already lost its own room, the others still have it.
        if (message.reason === "declined") this.waitingForHost = false;
        else this.stopWaiting();
        this.events.onJoinRejected(message.reason);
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
        this.stopWaiting();
        // This device asked another one just as a guest asked. The request on screen explains it.
        if (message.code === "notAllowed" && this.guestIsAsking) return;
        if (!this.connected) this.events.onError(message.code);
        break;
    }
  }

  private startWaiting(): void {
    this.waitingForHost = true;
    this.signaling.releaseRoom();
  }

  /** The other device cannot be joined, so this device keeps its own code. */
  private stopWaiting(): void {
    if (this.waitingForHost) this.signaling.keepRoom();
    this.waitingForHost = false;
  }

  private handleJoinRequested(guest: Device | null): void {
    // The request can arrive after both devices chose each other and started connecting.
    if (this.peer) return;
    // The server refuses to let this device join another one while a guest is asking.
    this.stopWaiting();
    this.guestIsAsking = true;
    this.events.onJoinRequested(guest);
  }

  private connectToGuest(): void {
    this.waitingForHost = false;
    this.guestIsAsking = false;
    this.signaling.releaseRoom();
    void this.connectPeer("host").start();
  }

  private handlePeerLeft(): void {
    // A guest who leaves before being accepted does not end the host's session.
    if (this.peer === null && !this.waitingForHost) {
      this.guestIsAsking = false;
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
