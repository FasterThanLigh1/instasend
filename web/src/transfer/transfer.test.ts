import { expect, it, vi } from "vitest";
import { FakeChannel } from "./fakeChannel";
import { CHUNK_BYTES } from "./protocol";
import { ReceivedFiles, type ReceivedFile } from "./receivedFiles";
import { FileReceiver } from "./receiver";
import { FileSender, type OutgoingFile } from "./sender";

it.each([0, 1, CHUNK_BYTES, CHUNK_BYTES * 3 + 7])("delivers identical contents for %i bytes", async (size) => {
  const contents = new Uint8Array(size).map((_, index) => (index * 31) % 251);
  const [senderEnd, receiverEnd] = FakeChannel.connectedPair();
  let files: ReceivedFile[] = [];
  let outgoing: OutgoingFile | null = null;

  const sender = new FileSender(senderEnd, (changed) => (outgoing = changed));
  const receiver: FileReceiver = new FileReceiver(
    receiverEnd,
    new ReceivedFiles((changed) => (files = changed)),
    (incoming) => {
      if (incoming?.status === "offered") queueMicrotask(() => receiver.accept());
    },
  );
  sender.offer(new File([contents], "danh bạ.vcf"));

  await vi.waitFor(() => expect(outgoing).toMatchObject({ status: "done", sentBytes: size }));
  expect(files).toMatchObject([{ name: "danh bạ.vcf", size }]);
  const received = await (await fetch(files[0]!.url)).arrayBuffer();
  expect(new Uint8Array(received)).toEqual(contents);
});
