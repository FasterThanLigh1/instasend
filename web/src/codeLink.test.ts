import { expect, it } from "vitest";
import { createCodeLink, readCodeHash } from "./codeLink";

const code = { roomId: "012345", password: "K7QRT9" };

it("reads back the code it put in a link", () => {
  const link = new URL(createCodeLink("https://instasend.example", code));

  expect(link.origin).toBe("https://instasend.example");
  expect(readCodeHash(link.hash)).toEqual(code);
});

it("keeps the code out of the part of the link that is sent to the server", () => {
  const link = new URL(createCodeLink("http://192.168.1.2:8080", code));

  expect(link.pathname + link.search).toBe("/");
});

it.each(["", "#", "#012345", "#12345-K7QRT9", "#012345-k7qrt9", "#012345-K7QRT9X", "#x012345-K7QRT9", "#012345-K7Q<T9"])(
  "ignores the hash %j",
  (hash) => {
    expect(readCodeHash(hash)).toBeNull();
  },
);
