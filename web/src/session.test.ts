import { beforeEach, expect, it, vi } from "vitest";
import type { RoomSignalingEvents } from "./roomSignaling";
import { Session, type SessionEvents } from "./session";
import type { ClientMessage, Device, ServerMessage } from "./signaling";
import { ReceivedFiles } from "./transfer/receivedFiles";

const { signaling, startPeer } = vi.hoisted(() => ({
  signaling: {
    events: null as unknown as RoomSignalingEvents,
    sent: [] as ClientMessage[],
    holdsRoom: true,
  },
  startPeer: vi.fn(),
}));

vi.mock("./roomSignaling", () => ({
  RoomSignaling: class {
    constructor(_deviceType: string, events: RoomSignalingEvents) {
      signaling.events = events;
    }
    send = (message: ClientMessage) => signaling.sent.push(message);
    releaseRoom = () => (signaling.holdsRoom = false);
    keepRoom = () => (signaling.holdsRoom = true);
    close() {}
  },
}));

vi.mock("./peer", async () => {
  const { FakeChannel } = await import("./transfer/fakeChannel");
  return {
    PeerConnection: class {
      outgoing = new FakeChannel();
      incoming = new FakeChannel();
      constructor(private readonly role: string) {}
      start = async () => startPeer(this.role);
      close() {}
    },
  };
});

const mac: Device = { roomId: "482913", deviceType: "mac" };
const iphone: Device = { roomId: "731204", deviceType: "iphone" };
const created: ServerMessage = { type: "roomCreated", roomId: "111222", password: "OLD", token: "secret" };

let session: Session;
let events: { [Name in keyof SessionEvents]: ReturnType<typeof vi.fn<SessionEvents[Name]>> };

const receive = (message: ServerMessage) => signaling.events.onMessage(message);

beforeEach(() => {
  signaling.sent = [];
  signaling.holdsRoom = true;
  startPeer.mockClear();
  events = {
    onRoomReady: vi.fn(),
    onCodeLost: vi.fn(),
    onReconnecting: vi.fn(),
    onPasswordChanged: vi.fn(),
    onNearbyChange: vi.fn(),
    onJoinRequested: vi.fn(),
    onJoinRequestCancelled: vi.fn(),
    onJoinRejected: vi.fn(),
    onConnecting: vi.fn(),
    onConnected: vi.fn(),
    onOutgoingChange: vi.fn(),
    onIncomingChange: vi.fn(),
    onError: vi.fn(),
    onEnded: vi.fn(),
  };
  session = new Session("iphone", new ReceivedFiles(() => {}), events);
  receive(created);
});

it("ignores a nearby list that arrives after a newer one", () => {
  receive({ type: "nearbyDevices", revision: 5, devices: [mac] });
  receive({ type: "nearbyDevices", revision: 4, devices: [] });

  expect(events.onNearbyChange.mock.calls).toEqual([[[mac]]]);
});

it("trusts lists from a restarted server", () => {
  receive({ type: "nearbyDevices", revision: 5, devices: [mac] });
  receive(created);
  receive({ type: "nearbyDevices", revision: 1, devices: [] });

  expect(events.onNearbyChange).toHaveBeenLastCalledWith([]);
});

it("keeps its own code when the chosen device is gone", () => {
  session.joinNearby(mac.roomId);
  expect(signaling.sent).toEqual([{ type: "joinNearby", roomId: mac.roomId }]);
  expect(signaling.holdsRoom).toBe(false);

  receive({ type: "joinRejected", reason: "deviceGone" });
  expect(events.onJoinRejected).toHaveBeenCalledWith("deviceGone");
  expect(signaling.holdsRoom).toBe(true);
});

it("tells who is asking, and says so when nobody knows", () => {
  receive({ type: "joinRequested", guest: iphone });
  expect(events.onJoinRequested).toHaveBeenLastCalledWith(iphone);

  receive({ type: "joinRequested" });
  expect(events.onJoinRequested).toHaveBeenLastCalledWith(null);
});

it("connects as host when both devices chose each other", () => {
  session.joinNearby(mac.roomId);
  receive({ type: "guestAccepted" });

  expect(startPeer.mock.calls).toEqual([["host"]]);
  expect(signaling.sent).toEqual([{ type: "joinNearby", roomId: mac.roomId }]);
  expect(signaling.holdsRoom).toBe(false);

  receive({ type: "joinRequested", guest: mac });
  expect(events.onJoinRequested).not.toHaveBeenCalled();
});

it("connects once when Accept was pressed before the answer came", () => {
  session.joinNearby(mac.roomId);
  receive({ type: "joinRequested", guest: mac });
  session.acceptGuest();
  receive({ type: "guestAccepted" });

  expect(startPeer).toHaveBeenCalledOnce();
});

it("shows the request instead of an error when a guest asks first", () => {
  session.joinNearby(mac.roomId);
  receive({ type: "joinRequested", guest: iphone });
  receive({ type: "error", code: "notAllowed" });

  expect(events.onError).not.toHaveBeenCalled();
  expect(signaling.holdsRoom).toBe(true);

  receive({ type: "peerLeft" });
  expect(events.onJoinRequestCancelled).toHaveBeenCalledOnce();
  expect(events.onEnded).not.toHaveBeenCalled();
});

it("still reports other errors", () => {
  session.joinNearby(mac.roomId);
  receive({ type: "error", code: "rateLimited" });

  expect(events.onError).toHaveBeenCalledWith("rateLimited");
  expect(signaling.holdsRoom).toBe(true);
});
