export const CHUNK_BYTES = 64 * 1024;
export const BUFFER_HIGH_BYTES = 1024 * 1024;
export const BUFFER_LOW_BYTES = 256 * 1024;
export const MAX_HELD_BYTES = 100 * 1024 * 1024;
export const MAX_NAME_LENGTH = 255;

export type RejectReason = "declined" | "notEnoughSpace" | "invalidOffer";

/** Sent by the device that owns the file. File contents follow as binary chunks. */
export type SenderMessage = { type: "fileOffer"; name: string; size: number } | { type: "fileAborted" };

/** Sent back by the device that receives the file. */
export type ReceiverMessage =
  | { type: "fileAccepted" }
  | { type: "fileRejected"; reason: RejectReason }
  | { type: "fileReceived" }
  | { type: "fileFailed" };

/** The part of RTCDataChannel that file transfer needs, so tests can replace it. */
export interface TransferChannel {
  readonly readyState: RTCDataChannelState;
  readonly bufferedAmount: number;
  send(data: string | ArrayBuffer): void;
  addEventListener(type: "message", listener: (event: MessageEvent) => void): void;
  addEventListener(type: "close" | "bufferedamountlow", listener: () => void): void;
  removeEventListener(type: "close" | "bufferedamountlow", listener: () => void): void;
}

/** Returns null when the text is not a message object. Field values are still untrusted. */
export function parseMessage(text: string): { type?: unknown; [field: string]: unknown } | null {
  try {
    const parsed: unknown = JSON.parse(text);
    return typeof parsed === "object" && parsed !== null ? (parsed as Record<string, unknown>) : null;
  } catch {
    return null;
  }
}
