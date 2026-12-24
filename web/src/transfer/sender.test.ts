import { beforeEach, describe, expect, it, vi } from "vitest";
import { FakeChannel } from "./fakeChannel";
import { BUFFER_HIGH_BYTES, CHUNK_BYTES, MAX_HELD_BYTES } from "./protocol";
import { FileSender, type OutgoingFile } from "./sender";

const fileOfSize = (size: number) => new File([new Uint8Array(size)], "report.pdf");

describe("FileSender", () => {
  let channel: FakeChannel;
  let sender: FileSender;
  let state: OutgoingFile;

  beforeEach(() => {
    channel = new FakeChannel();
    sender = new FileSender(channel, (outgoing) => (state = outgoing));
  });

  it("sends nothing but the offer before the receiver accepts", async () => {
    sender.offer(fileOfSize(10));
    await new Promise((resolve) => setTimeout(resolve, 10));
    expect(channel.sent).toEqual([JSON.stringify({ type: "fileOffer", name: "report.pdf", size: 10 })]);
    expect(state.status).toBe("waiting");
  });

  it("refuses a file over the limit without offering it", () => {
    const file = fileOfSize(1);
    Object.defineProperty(file, "size", { value: MAX_HELD_BYTES + 1 });
    sender.offer(file);
    expect(state).toMatchObject({ status: "failed", error: "tooLarge" });
    expect(channel.sent).toEqual([]);
  });

  it("is done only after the receiver confirms", async () => {
    sender.offer(fileOfSize(CHUNK_BYTES + 1));
    channel.receiveMessage({ type: "fileAccepted" });
    await vi.waitFor(() => expect(state.sentBytes).toBe(CHUNK_BYTES + 1));
    expect(channel.sentChunks.map((chunk) => chunk.byteLength)).toEqual([CHUNK_BYTES, 1]);
    expect(state.status).toBe("sending");
    channel.receiveMessage({ type: "fileReceived" });
    expect(state.status).toBe("done");
  });

  it("can offer another file after a rejection", () => {
    sender.offer(fileOfSize(1));
    channel.receiveMessage({ type: "fileRejected", reason: "declined" });
    expect(state).toMatchObject({ status: "failed", error: "declined" });
    sender.offer(fileOfSize(2));
    expect(state).toMatchObject({ status: "waiting", size: 2 });
  });

  it("pauses while the buffer is full", async () => {
    channel.bufferedAmount = BUFFER_HIGH_BYTES + 1;
    sender.offer(fileOfSize(10));
    channel.receiveMessage({ type: "fileAccepted" });
    await new Promise((resolve) => setTimeout(resolve, 10));
    expect(channel.sentChunks).toHaveLength(0);

    channel.bufferedAmount = 0;
    channel.dispatchEvent(new Event("bufferedamountlow"));
    await vi.waitFor(() => expect(channel.sentChunks).toHaveLength(1));
  });

  it("stops when the channel closes while waiting for buffer space", async () => {
    channel.bufferedAmount = BUFFER_HIGH_BYTES + 1;
    sender.offer(fileOfSize(10));
    channel.receiveMessage({ type: "fileAccepted" });
    await new Promise((resolve) => setTimeout(resolve, 10));
    channel.close();
    await new Promise((resolve) => setTimeout(resolve, 10));
    expect(state).toMatchObject({ status: "failed", error: "connectionLost" });
    expect(channel.sentChunks).toHaveLength(0);
  });

  it("tells the receiver when the file cannot be read", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    const file = fileOfSize(10);
    file.slice = () => ({ arrayBuffer: () => Promise.reject(new Error("file changed")) }) as unknown as Blob;
    sender.offer(file);
    channel.receiveMessage({ type: "fileAccepted" });
    await vi.waitFor(() => expect(state).toMatchObject({ status: "failed", error: "unreadable" }));
    expect(channel.sentMessages.at(-1)).toEqual({ type: "fileAborted" });
  });
});
