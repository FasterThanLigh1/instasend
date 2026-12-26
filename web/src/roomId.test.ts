import { expect, it } from "vitest";
import { formatRoomId } from "./roomId";

it("splits an ID into two groups and keeps leading zeros", () => {
  expect(formatRoomId("731204")).toBe("731 204");
  expect(formatRoomId("000042")).toBe("000 042");
});
