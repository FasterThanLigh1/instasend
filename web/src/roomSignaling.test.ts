import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { RoomSignaling } from "./roomSignaling";
import { savedRoom } from "./savedRoom";
import type { ClientMessage, ServerMessage, SignalingEvents } from "./signaling";

interface FakeConnection {
  events: SignalingEvents;
  sent: ClientMessage[];
  closed: boolean;
}

const created: ServerMessage = { type: "roomCreated", roomId: "123456", password: "OLD", token: "secret" };
const rejoined: ServerMessage = { type: "roomRejoined", roomId: "123456", password: "OLD" };

let page: EventTarget & { visibilityState: string };
let connections: FakeConnection[];
let messages: ServerMessage[];
let onReconnecting: ReturnType<typeof vi.fn<() => void>>;
let onLost: ReturnType<typeof vi.fn<() => void>>;

function start(): RoomSignaling {
  return new RoomSignaling("mac", { onMessage: (message) => messages.push(message), onReconnecting, onLost }, (events) => {
    const connection: FakeConnection = { events, sent: [], closed: false };
    connections.push(connection);
    return { send: (message) => connection.sent.push(message), close: () => (connection.closed = true) };
  });
}

const latest = () => connections.at(-1)!;

function show(state: "visible" | "hidden") {
  page.visibilityState = state;
  page.dispatchEvent(new Event("visibilitychange"));
}

function startWithRoom(): RoomSignaling {
  const signaling = start();
  latest().events.onOpen();
  latest().events.onMessage(created);
  return signaling;
}

beforeEach(() => {
  vi.useFakeTimers();
  const stored = new Map<string, string>();
  vi.stubGlobal("sessionStorage", {
    getItem: (key: string) => stored.get(key) ?? null,
    setItem: (key: string, value: string) => stored.set(key, value),
    removeItem: (key: string) => stored.delete(key),
  });
  page = Object.assign(new EventTarget(), { visibilityState: "visible" });
  vi.stubGlobal("document", page);
  connections = [];
  messages = [];
  onReconnecting = vi.fn();
  onLost = vi.fn();
});

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it("takes the room back after a dropped connection", () => {
  startWithRoom();
  latest().events.onClosed();
  expect(onReconnecting).toHaveBeenCalledOnce();
  vi.advanceTimersByTime(1_000);
  expect(connections).toHaveLength(2);
  latest().events.onOpen();
  expect(latest().sent).toEqual([{ type: "rejoinRoom", token: "secret" }]);
  latest().events.onMessage(rejoined);
  expect(messages.at(-1)).toEqual(rejoined);
  expect(onLost).not.toHaveBeenCalled();
});

it("takes the room back after a reload", () => {
  startWithRoom().close();
  start();
  latest().events.onOpen();
  expect(latest().sent).toEqual([{ type: "rejoinRoom", token: "secret" }]);
});

it("gives up after a minute, and a retry still uses the same room", () => {
  startWithRoom();
  for (let elapsed = 0; elapsed <= 70 && onLost.mock.calls.length === 0; elapsed += 5) {
    latest().events.onClosed();
    vi.advanceTimersByTime(5_000);
  }
  expect(onLost).toHaveBeenCalledOnce();
  start();
  latest().events.onOpen();
  expect(latest().sent).toEqual([{ type: "rejoinRoom", token: "secret" }]);
});

it("waits while hidden and reconnects when the user returns", () => {
  startWithRoom();
  show("hidden");
  latest().events.onClosed();
  vi.advanceTimersByTime(300_000);
  expect(connections).toHaveLength(1);
  expect(onLost).not.toHaveBeenCalled();
  show("visible");
  expect(connections).toHaveLength(2);
});

it("does not trust an open connection after a long absence", () => {
  startWithRoom();
  show("hidden");
  vi.advanceTimersByTime(4_000);
  show("visible");
  expect(connections).toHaveLength(1);

  show("hidden");
  vi.advanceTimersByTime(5_000);
  show("visible");
  expect(connections).toHaveLength(2);
  expect(connections[0]!.closed).toBe(true);

  connections[0]!.events.onClosed();
  vi.advanceTimersByTime(10_000);
  expect(connections).toHaveLength(2);
});

it("reports a password that changed while away", () => {
  startWithRoom();
  latest().events.onClosed();
  vi.advanceTimersByTime(1_000);
  latest().events.onMessage({ ...rejoined, password: "NEW" });
  expect(messages).toContainEqual({ type: "passwordChanged", password: "NEW" });
  expect(savedRoom.load()).toEqual({ token: "secret", password: "NEW" });
});

it("asks for a new room when the old one is gone", () => {
  startWithRoom().close();
  start();
  latest().events.onOpen();
  latest().events.onMessage({ type: "rejoinRejected" });
  expect(latest().sent.at(-1)).toEqual({ type: "createRoom", deviceType: "mac" });
  expect(messages.at(-1)).toEqual({ type: "rejoinRejected" });
  expect(savedRoom.load()).toBeNull();
});

it("does not fight another tab for the room", () => {
  startWithRoom();
  latest().events.onMessage({ type: "replaced" });
  latest().events.onClosed();
  vi.advanceTimersByTime(60_000);
  show("hidden");
  vi.advanceTimersByTime(60_000);
  show("visible");
  expect(connections).toHaveLength(1);
});

it("comes back only while it holds the room", () => {
  const signaling = startWithRoom();
  signaling.releaseRoom();
  expect(savedRoom.load()).toBeNull();
  signaling.keepRoom();
  expect(savedRoom.load()).toEqual({ token: "secret", password: "OLD" });
  signaling.releaseRoom();
  latest().events.onClosed();
  expect(onLost).toHaveBeenCalledOnce();
});

it("cancels the code when leaving the room", () => {
  startWithRoom().leaveRoom();
  expect(latest().sent.at(-1)).toEqual({ type: "leaveRoom" });
  expect(savedRoom.load()).toBeNull();
});

it("tries again when the server refuses to rejoin for now", () => {
  startWithRoom().close();
  start();
  latest().events.onMessage({ type: "error", code: "rateLimited" });
  expect(messages.at(-1)).toEqual(created);
  vi.advanceTimersByTime(1_000);
  expect(connections).toHaveLength(3);
});

it("works when the browser blocks storage", () => {
  const refuse = () => {
    throw new Error("blocked");
  };
  vi.stubGlobal("sessionStorage", { getItem: refuse, setItem: refuse, removeItem: refuse });
  startWithRoom();
  latest().events.onClosed();
  vi.advanceTimersByTime(1_000);
  latest().events.onOpen();
  expect(latest().sent).toEqual([{ type: "rejoinRoom", token: "secret" }]);
});
