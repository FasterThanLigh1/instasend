import type { DeviceType } from "./deviceType";
import { savedRoom, type HostedRoom } from "./savedRoom";
import { SignalingClient, type ClientMessage, type ServerMessage, type SignalingEvents } from "./signaling";

const RETRY_DELAYS_MS = [1_000, 2_000, 4_000, 5_000];
const GIVE_UP_AFTER_MS = 60_000;
/** Phones can drop the connection of a hidden page without telling it. Short absences are safe. */
const HIDDEN_BEFORE_REJOIN_MS = 5_000;

export interface RoomSignalingEvents {
  onMessage(message: ServerMessage): void;
  onReconnecting(): void;
  /** The connection is lost and will not come back on its own. */
  onLost(): void;
}

type Connection = Pick<SignalingClient, "send" | "close">;

/** Signaling that takes this device's room back after a dropped connection or a reload. */
export class RoomSignaling {
  private connection: Connection | null = null;
  private room: HostedRoom | null = savedRoom.load();
  /** False once the room is given up, for example to join another one. */
  private holdsRoom = this.room !== null;
  private rejoining = false;
  private closed = false;
  private retryCount = 0;
  private reconnectingSince = Date.now();
  private hiddenSince: number | null = null;
  private retryTimer: ReturnType<typeof setTimeout> | undefined;

  constructor(
    private readonly deviceType: DeviceType,
    private readonly events: RoomSignalingEvents,
    private readonly connect: (events: SignalingEvents) => Connection = (events) => new SignalingClient(events),
  ) {
    document.addEventListener("visibilitychange", this.handleVisibilityChange);
    this.open();
  }

  send(message: ClientMessage): void {
    this.connection?.send(message);
  }

  /** Stops coming back to the room, because this device joins another one or accepted a guest. */
  releaseRoom(): void {
    this.holdsRoom = false;
    savedRoom.clear();
  }

  /** Undoes releaseRoom() when joining the other room failed. */
  keepRoom(): void {
    if (!this.room) return;
    this.holdsRoom = true;
    savedRoom.save(this.room);
  }

  /** Makes the current code stop working right away. */
  leaveRoom(): void {
    this.send({ type: "leaveRoom" });
    this.releaseRoom();
  }

  close(): void {
    this.closed = true;
    clearTimeout(this.retryTimer);
    document.removeEventListener("visibilitychange", this.handleVisibilityChange);
    this.connection?.close();
  }

  private open(): void {
    clearTimeout(this.retryTimer);
    const previous = this.connection;
    this.connection = null;
    previous?.close();

    const token = this.holdsRoom ? this.room?.token : undefined;
    this.rejoining = token !== undefined;
    const connection = this.connect({
      onOpen: () => connection.send(token === undefined ? this.createRoomMessage() : { type: "rejoinRoom", token }),
      onMessage: (message) => {
        if (this.connection === connection) this.handleMessage(message);
      },
      onClosed: () => {
        if (this.connection === connection) this.handleClosed();
      },
    });
    this.connection = connection;
  }

  private createRoomMessage(): ClientMessage {
    return { type: "createRoom", deviceType: this.deviceType };
  }

  private handleMessage(message: ServerMessage): void {
    if (this.closed) return;
    switch (message.type) {
      case "roomCreated":
        this.remember({ token: message.token, password: message.password });
        break;
      case "roomRejoined":
        this.finishRejoin(message.password);
        break;
      case "passwordChanged":
        if (this.room) this.remember({ ...this.room, password: message.password });
        break;
      case "rejoinRejected":
        this.rejoining = false;
        this.releaseRoom();
        this.send(this.createRoomMessage());
        break;
      case "replaced":
      case "roomExpired":
        this.releaseRoom();
        break;
      case "error":
        if (this.rejoining) {
          this.connection?.close();
          this.handleClosed();
          return;
        }
        break;
    }
    this.events.onMessage(message);
  }

  private finishRejoin(password: string): void {
    this.rejoining = false;
    this.retryCount = 0;
    if (!this.room) return;
    const changed = this.room.password !== password;
    this.remember({ ...this.room, password });
    // Someone guessed wrong too often while this device was away.
    if (changed) this.events.onMessage({ type: "passwordChanged", password });
  }

  private remember(room: HostedRoom): void {
    this.room = room;
    this.keepRoom();
  }

  private handleClosed(): void {
    this.connection = null;
    if (this.closed) return;
    if (!this.holdsRoom) {
      this.events.onLost();
      return;
    }
    if (this.retryCount === 0) {
      this.reconnectingSince = Date.now();
      this.events.onReconnecting();
    }
    // A hidden page waits: it reconnects as soon as the user returns.
    if (document.visibilityState === "hidden") return;
    if (Date.now() - this.reconnectingSince >= GIVE_UP_AFTER_MS) {
      this.events.onLost();
      return;
    }
    const delay = RETRY_DELAYS_MS[Math.min(this.retryCount, RETRY_DELAYS_MS.length - 1)];
    this.retryCount += 1;
    this.retryTimer = setTimeout(() => this.open(), delay);
  }

  private readonly handleVisibilityChange = (): void => {
    if (document.visibilityState === "hidden") {
      this.hiddenSince = Date.now();
      return;
    }
    const hiddenFor = this.hiddenSince === null ? 0 : Date.now() - this.hiddenSince;
    this.hiddenSince = null;
    const mayBeDead = this.connection === null || hiddenFor >= HIDDEN_BEFORE_REJOIN_MS;
    if (!this.holdsRoom || !mayBeDead) return;
    this.retryCount = 0;
    this.reconnectingSince = Date.now();
    this.events.onReconnecting();
    this.open();
  };
}
