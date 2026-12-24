import type { SessionSignal } from "./signaling";
import { BUFFER_LOW_BYTES } from "./transfer/protocol";

const CONNECT_TIMEOUT_MS = 15_000;
const HOST_TO_GUEST_CHANNEL_ID = 0;
const GUEST_TO_HOST_CHANNEL_ID = 1;

export type PeerRole = "host" | "guest";

export interface PeerEvents {
  onSignal(signal: SessionSignal): void;
  onConnected(): void;
  /** Called once, when the connection fails or ends for any reason except close(). */
  onLost(wasConnected: boolean): void;
}

/** The direct WebRTC connection, with one data channel for each direction. */
export class PeerConnection {
  readonly outgoing: RTCDataChannel;
  readonly incoming: RTCDataChannel;
  private readonly connection = new RTCPeerConnection({ iceServers: [] });
  private readonly connectTimer: ReturnType<typeof setTimeout>;
  private connected = false;
  private ended = false;

  constructor(
    private readonly role: PeerRole,
    private readonly events: PeerEvents,
  ) {
    const hostToGuest = this.createChannel("host-to-guest", HOST_TO_GUEST_CHANNEL_ID);
    const guestToHost = this.createChannel("guest-to-host", GUEST_TO_HOST_CHANNEL_ID);
    this.outgoing = role === "host" ? hostToGuest : guestToHost;
    this.incoming = role === "host" ? guestToHost : hostToGuest;
    this.outgoing.bufferedAmountLowThreshold = BUFFER_LOW_BYTES;

    this.connection.addEventListener("icecandidate", ({ candidate }) => {
      if (candidate) events.onSignal({ candidate: candidate.toJSON() });
    });
    this.connection.addEventListener("connectionstatechange", () => {
      if (this.connection.connectionState === "failed") this.lose();
    });
    this.connectTimer = setTimeout(() => this.lose(), CONNECT_TIMEOUT_MS);
  }

  /** The host starts, after accepting the guest. */
  async start(): Promise<void> {
    if (this.role !== "host") return;
    try {
      await this.connection.setLocalDescription();
      this.sendLocalDescription();
    } catch (error) {
      this.loseBecauseOf(error);
    }
  }

  async receiveSignal(signal: SessionSignal): Promise<void> {
    try {
      if ("candidate" in signal) {
        await this.connection.addIceCandidate(signal.candidate);
        return;
      }
      await this.connection.setRemoteDescription(signal.description);
      if (signal.description.type === "offer") {
        await this.connection.setLocalDescription();
        this.sendLocalDescription();
      }
    } catch (error) {
      this.loseBecauseOf(error);
    }
  }

  close(): void {
    this.ended = true;
    clearTimeout(this.connectTimer);
    this.connection.close();
  }

  private createChannel(label: string, id: number): RTCDataChannel {
    const channel = this.connection.createDataChannel(label, { negotiated: true, id });
    channel.binaryType = "arraybuffer";
    channel.addEventListener("open", () => this.checkConnected());
    channel.addEventListener("close", () => this.lose());
    return channel;
  }

  private checkConnected(): void {
    const bothOpen = this.outgoing.readyState === "open" && this.incoming.readyState === "open";
    if (this.ended || this.connected || !bothOpen) return;
    this.connected = true;
    clearTimeout(this.connectTimer);
    this.events.onConnected();
  }

  private sendLocalDescription(): void {
    const description = this.connection.localDescription;
    if (description && !this.ended) this.events.onSignal({ description: description.toJSON() });
  }

  private loseBecauseOf(error: unknown): void {
    if (!this.ended) console.error("WebRTC negotiation failed", error);
    this.lose();
  }

  private lose(): void {
    if (this.ended) return;
    this.close();
    this.events.onLost(this.connected);
  }
}
