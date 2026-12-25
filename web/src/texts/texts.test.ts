import { expect, it } from "vitest";
import { language } from "../language";
import type { OutgoingFile } from "../transfer/sender";
import { describeOutgoing, describeProblem, formatSize, type Problem } from ".";

const sending = { name: "report.pdf", size: 1000, sentBytes: 429, status: "sending" } as OutgoingFile;

it("follows the current language", () => {
  language.value = "vi";
  expect(describeOutgoing(sending)).toBe("Đang gửi 42%");
  expect(formatSize(3_000_000)).toBe("2,9 MB");

  language.value = "en";
  expect(describeOutgoing(sending)).toBe("Sending 42%");
  expect(formatSize(3_000_000)).toBe("2.9 MB");
});

it("still explains a problem it does not know", () => {
  language.value = "en";

  expect(describeProblem("newerThanThisPage" as Problem)).toBe(describeProblem("serverError"));
});
