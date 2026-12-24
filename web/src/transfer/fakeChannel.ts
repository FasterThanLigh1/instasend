import type { TransferChannel } from "./protocol";

/** An in-memory data channel for tests. */
export class FakeChannel implements TransferChannel {
  private readonly events = new EventTarget();
  readyState: RTCDataChannelState = "open";
  bufferedAmount = 0;
  sent: (string | ArrayBuffer)[] = [];
  otherEnd: FakeChannel | null = null;

  static connectedPair(): [FakeChannel, FakeChannel] {
    const first = new FakeChannel();
    const second = new FakeChannel();
    first.otherEnd = second;
    second.otherEnd = first;
    return [first, second];
  }

  send(data: string | ArrayBuffer): void {
    if (this.readyState !== "open") throw new Error("channel is closed");
    this.sent.push(data);
    const otherEnd = this.otherEnd;
    if (otherEnd) queueMicrotask(() => otherEnd.receive(data));
  }

  addEventListener(type: string, listener: (event: MessageEvent) => void): void {
    this.events.addEventListener(type, listener as EventListener);
  }

  removeEventListener(type: string, listener: (event: MessageEvent) => void): void {
    this.events.removeEventListener(type, listener as EventListener);
  }

  dispatchEvent(event: Event): void {
    this.events.dispatchEvent(event);
  }

  receive(data: unknown): void {
    this.dispatchEvent(new MessageEvent("message", { data }));
  }

  receiveMessage(message: object): void {
    this.receive(JSON.stringify(message));
  }

  close(): void {
    this.readyState = "closed";
    this.dispatchEvent(new Event("close"));
  }

  get sentMessages(): Record<string, unknown>[] {
    return this.sent.filter((data) => typeof data === "string").map((data) => JSON.parse(data as string));
  }

  get sentChunks(): ArrayBuffer[] {
    return this.sent.filter((data) => data instanceof ArrayBuffer) as ArrayBuffer[];
  }
}
