import { beforeEach, describe, expect, it } from "vitest";
import { FakeChannel } from "./fakeChannel";
import { MAX_HELD_BYTES } from "./protocol";
import { ReceivedFiles, type ReceivedFile } from "./receivedFiles";
import { FileReceiver, type IncomingFile } from "./receiver";

describe("FileReceiver", () => {
  let channel: FakeChannel;
  let receiver: FileReceiver;
  let receivedFiles: ReceivedFiles;
  let files: ReceivedFile[];
  let state: IncomingFile | null;

  beforeEach(() => {
    files = [];
    state = null;
    channel = new FakeChannel();
    receivedFiles = new ReceivedFiles((changed) => (files = changed));
    receiver = new FileReceiver(channel, receivedFiles, (incoming) => (state = incoming));
  });

  const offer = (size: unknown, name: unknown = "contacts.csv") =>
    channel.receiveMessage({ type: "fileOffer", name, size });

  it("offers the file for saving only when it is complete", () => {
    offer(3);
    receiver.accept();
    channel.receive(new ArrayBuffer(2));
    expect(files).toEqual([]);
    channel.receive(new ArrayBuffer(1));
    expect(files).toMatchObject([{ name: "contacts.csv", size: 3 }]);
    expect(channel.sentMessages.at(-1)).toEqual({ type: "fileReceived" });
  });

  it("ignores contents sent before the user accepts", () => {
    offer(3);
    channel.receive(new ArrayBuffer(3));
    expect(state).toMatchObject({ status: "offered", receivedBytes: 0 });
    expect(files).toEqual([]);
  });

  it("completes an empty file", () => {
    offer(0);
    receiver.accept();
    expect(files).toMatchObject([{ size: 0 }]);
  });

  it("tells the sender when the user declines", () => {
    offer(3);
    receiver.decline();
    expect(channel.sentMessages).toEqual([{ type: "fileRejected", reason: "declined" }]);
    expect(state).toBeNull();
  });

  it("drops the file when more bytes arrive than declared", () => {
    offer(3);
    receiver.accept();
    channel.receive(new ArrayBuffer(4));
    expect(state).toMatchObject({ status: "failed", error: "invalidData" });
    expect(channel.sentMessages.at(-1)).toEqual({ type: "fileFailed" });
    expect(files).toEqual([]);
  });

  it("counts unsaved files toward the limit until they are removed", () => {
    offer(10);
    receiver.accept();
    channel.receive(new ArrayBuffer(10));

    offer(MAX_HELD_BYTES - 9);
    expect(state).toMatchObject({ status: "failed", error: "notEnoughSpace" });
    expect(channel.sentMessages.at(-1)).toEqual({ type: "fileRejected", reason: "notEnoughSpace" });

    receivedFiles.remove(files[0]!.id);
    offer(MAX_HELD_BYTES - 9);
    expect(state).toMatchObject({ status: "offered" });
  });

  it.each([[-1], [1.5], ["3"], [undefined]])("rejects an offer with size %s", (size) => {
    offer(size);
    expect(state).toBeNull();
    expect(channel.sentMessages).toEqual([{ type: "fileRejected", reason: "invalidOffer" }]);
  });

  it("does not keep a partial file when the connection is lost", () => {
    offer(3);
    receiver.accept();
    channel.receive(new ArrayBuffer(2));
    channel.close();
    expect(state).toMatchObject({ status: "failed", error: "connectionLost" });
    expect(files).toEqual([]);
  });

  it("keeps complete files when the connection is lost", () => {
    offer(1);
    receiver.accept();
    channel.receive(new ArrayBuffer(1));
    channel.close();
    expect(files).toHaveLength(1);
  });

  it("drops the file when the sender stops", () => {
    offer(3);
    receiver.accept();
    channel.receiveMessage({ type: "fileAborted" });
    expect(state).toMatchObject({ status: "failed", error: "senderStopped" });
  });
});
