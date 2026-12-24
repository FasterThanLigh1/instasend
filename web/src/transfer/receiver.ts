import {
  MAX_HELD_BYTES,
  MAX_NAME_LENGTH,
  parseMessage,
  type ReceiverMessage,
  type RejectReason,
  type TransferChannel,
} from "./protocol";
import type { ReceivedFiles } from "./receivedFiles";

// The type declared by the other device is not trusted: an HTML blob would run inside this app.
const SAFE_BLOB_TYPE = "application/octet-stream";

export type ReceiveError = "notEnoughSpace" | "invalidData" | "senderStopped" | "connectionLost";

export interface IncomingFile {
  name: string;
  size: number;
  receivedBytes: number;
  status: "offered" | "receiving" | "done" | "failed";
  error?: ReceiveError;
}

/** Receives one file at a time over its own channel. */
export class FileReceiver {
  private state: IncomingFile | null = null;
  private chunks: ArrayBuffer[] = [];

  constructor(
    private readonly channel: TransferChannel,
    private readonly receivedFiles: ReceivedFiles,
    private readonly onChange: (incoming: IncomingFile | null) => void,
  ) {
    channel.addEventListener("message", (event) => this.receiveData(event.data));
    channel.addEventListener("close", () => this.handleClose());
  }

  accept(): void {
    if (this.state?.status !== "offered") return;
    this.send({ type: "fileAccepted" });
    this.update({ status: "receiving" });
    this.finishWhenComplete();
  }

  decline(): void {
    if (this.state?.status !== "offered") return;
    this.reject("declined");
    this.clear();
  }

  private receiveData(data: unknown): void {
    if (data instanceof ArrayBuffer) {
      this.receiveChunk(data);
      return;
    }
    const message = typeof data === "string" ? parseMessage(data) : null;
    if (message?.type === "fileOffer") this.receiveOffer(message.name, message.size);
    if (message?.type === "fileAborted" && this.isReceiving) this.fail("senderStopped");
  }

  private get isReceiving(): boolean {
    return this.state?.status === "receiving";
  }

  private receiveOffer(name: unknown, size: unknown): void {
    const isBusy = this.isReceiving || this.state?.status === "offered";
    if (isBusy || !isValidName(name) || !isValidSize(size)) {
      this.reject("invalidOffer");
      return;
    }
    this.state = { name, size, receivedBytes: 0, status: "offered" };
    if (this.receivedFiles.totalBytes + size > MAX_HELD_BYTES) {
      this.reject("notEnoughSpace");
      this.fail("notEnoughSpace");
      return;
    }
    this.update({});
  }

  private receiveChunk(chunk: ArrayBuffer): void {
    // Chunks still on their way after a failure are dropped.
    if (!this.state || !this.isReceiving) return;
    const receivedBytes = this.state.receivedBytes + chunk.byteLength;
    if (receivedBytes > this.state.size) {
      this.send({ type: "fileFailed" });
      this.fail("invalidData");
      return;
    }
    this.chunks.push(chunk);
    this.update({ receivedBytes });
    this.finishWhenComplete();
  }

  private finishWhenComplete(): void {
    if (!this.state || this.state.receivedBytes !== this.state.size) return;
    const contents = new Blob(this.chunks, { type: SAFE_BLOB_TYPE });
    this.chunks = [];
    this.receivedFiles.add(this.state.name, contents);
    this.send({ type: "fileReceived" });
    this.update({ status: "done" });
  }

  private handleClose(): void {
    if (this.isReceiving) this.fail("connectionLost");
    if (this.state?.status === "offered") this.clear();
  }

  private reject(reason: RejectReason): void {
    this.send({ type: "fileRejected", reason });
  }

  private send(message: ReceiverMessage): void {
    if (this.channel.readyState === "open") this.channel.send(JSON.stringify(message));
  }

  private fail(error: ReceiveError): void {
    this.chunks = [];
    this.update({ status: "failed", error });
  }

  private clear(): void {
    this.state = null;
    this.onChange(null);
  }

  private update(change: Partial<IncomingFile>): void {
    this.state = { ...this.state!, ...change };
    this.onChange(this.state);
  }
}

function isValidName(name: unknown): name is string {
  return typeof name === "string" && name.length > 0 && name.length <= MAX_NAME_LENGTH;
}

function isValidSize(size: unknown): size is number {
  return typeof size === "number" && Number.isSafeInteger(size) && size >= 0;
}
