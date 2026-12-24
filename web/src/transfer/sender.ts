import {
  BUFFER_HIGH_BYTES,
  CHUNK_BYTES,
  MAX_HELD_BYTES,
  parseMessage,
  type SenderMessage,
  type TransferChannel,
} from "./protocol";

export type SendError =
  | "tooLarge"
  | "declined"
  | "notEnoughSpace"
  | "unreadable"
  | "receiverFailed"
  | "connectionLost";

export interface OutgoingFile {
  name: string;
  size: number;
  sentBytes: number;
  status: "waiting" | "sending" | "done" | "failed";
  error?: SendError;
}

/** Sends one file at a time over its own channel. */
export class FileSender {
  private file: File | null = null;
  private state: OutgoingFile | null = null;

  constructor(
    private readonly channel: TransferChannel,
    private readonly onChange: (outgoing: OutgoingFile) => void,
  ) {
    channel.addEventListener("message", (event) => this.receiveMessage(event.data));
    channel.addEventListener("close", () => this.fail("connectionLost"));
  }

  get isBusy(): boolean {
    return this.state?.status === "waiting" || this.state?.status === "sending";
  }

  offer(file: File): void {
    if (this.isBusy) return;
    this.file = file;
    this.state = { name: file.name, size: file.size, sentBytes: 0, status: "waiting" };
    if (file.size > MAX_HELD_BYTES) {
      this.fail("tooLarge");
      return;
    }
    if (this.channel.readyState !== "open") {
      this.fail("connectionLost");
      return;
    }
    this.send({ type: "fileOffer", name: file.name, size: file.size });
    this.update({});
  }

  private receiveMessage(data: unknown): void {
    if (typeof data !== "string" || !this.state) return;
    const message = parseMessage(data);
    switch (message?.type) {
      case "fileAccepted":
        if (this.state.status === "waiting") void this.sendContents();
        break;
      case "fileRejected":
        if (this.state.status === "waiting") {
          this.fail(message.reason === "notEnoughSpace" ? "notEnoughSpace" : "declined");
        }
        break;
      case "fileReceived":
        if (this.state.status === "sending" && this.state.sentBytes === this.state.size) {
          this.update({ status: "done" });
        }
        break;
      case "fileFailed":
        this.fail("receiverFailed");
        break;
    }
  }

  private async sendContents(): Promise<void> {
    const file = this.file!;
    const isCurrent = () => this.file === file && this.state?.status === "sending";
    this.update({ status: "sending" });

    try {
      for (let offset = 0; offset < file.size; offset += CHUNK_BYTES) {
        const chunk = await file.slice(offset, offset + CHUNK_BYTES).arrayBuffer();
        await this.waitForBufferSpace();
        if (!isCurrent()) return;
        this.channel.send(chunk);
        this.update({ sentBytes: offset + chunk.byteLength });
      }
    } catch (error) {
      if (!isCurrent()) return;
      console.error("Sending stopped", error);
      this.send({ type: "fileAborted" });
      this.fail("unreadable");
    }
  }

  private waitForBufferSpace(): Promise<void> {
    if (this.channel.bufferedAmount <= BUFFER_HIGH_BYTES) return Promise.resolve();
    return new Promise((resolve) => {
      const finish = () => {
        this.channel.removeEventListener("bufferedamountlow", finish);
        this.channel.removeEventListener("close", finish);
        resolve();
      };
      this.channel.addEventListener("bufferedamountlow", finish);
      this.channel.addEventListener("close", finish);
    });
  }

  private send(message: SenderMessage): void {
    if (this.channel.readyState === "open") this.channel.send(JSON.stringify(message));
  }

  private fail(error: SendError): void {
    if (this.isBusy) this.update({ status: "failed", error });
  }

  private update(change: Partial<OutgoingFile>): void {
    this.state = { ...this.state!, ...change };
    this.onChange(this.state);
  }
}
