import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ScreenWakeLock } from "./screenWakeLock";

let page: EventTarget & { visibilityState: string };
let release: ReturnType<typeof vi.fn>;
let request: ReturnType<typeof vi.fn>;
let available: boolean | undefined;
let wakeLock: ScreenWakeLock;

const settle = () => new Promise((resolve) => setTimeout(resolve));

beforeEach(() => {
  page = Object.assign(new EventTarget(), { visibilityState: "visible" });
  release = vi.fn(async () => {});
  request = vi.fn(async () => ({ release }));
  available = undefined;
  vi.stubGlobal("document", page);
  vi.stubGlobal("navigator", { wakeLock: { request } });
  wakeLock = new ScreenWakeLock((changed) => (available = changed));
});

afterEach(() => vi.unstubAllGlobals());

it("holds the lock until stopped", async () => {
  wakeLock.start();
  await settle();
  expect(available).toBe(true);
  expect(release).not.toHaveBeenCalled();
  wakeLock.stop();
  expect(release).toHaveBeenCalledOnce();
});

it("asks again when the page becomes visible, but not after stopping", async () => {
  wakeLock.start();
  await settle();
  page.visibilityState = "hidden";
  page.dispatchEvent(new Event("visibilitychange"));
  expect(request).toHaveBeenCalledTimes(1);
  page.visibilityState = "visible";
  page.dispatchEvent(new Event("visibilitychange"));
  await settle();
  expect(request).toHaveBeenCalledTimes(2);
  wakeLock.stop();
  page.dispatchEvent(new Event("visibilitychange"));
  expect(request).toHaveBeenCalledTimes(2);
});

it("releases a lock that arrives after stopping", async () => {
  wakeLock.start();
  wakeLock.stop();
  await settle();
  expect(release).toHaveBeenCalledOnce();
  expect(available).toBeUndefined();
});

it("reports when the browser refuses or has no support", async () => {
  request.mockRejectedValue(new Error("low battery"));
  wakeLock.start();
  await settle();
  expect(available).toBe(false);

  wakeLock.stop();
  vi.stubGlobal("navigator", {});
  available = undefined;
  wakeLock.start();
  await settle();
  expect(available).toBe(false);
});
