import { computed } from "vue";
import type { DeviceType } from "../deviceType";
import { language, type Language } from "../language";
import { formatRoomId } from "../roomId";
import type { Device } from "../signaling";
import type { IncomingFile } from "../transfer/receiver";
import type { OutgoingFile } from "../transfer/sender";
import { english } from "./english";
import { vietnamese, type Problem, type Texts } from "./vietnamese";

export type { CodeNotice, Problem } from "./vietnamese";

const BYTES_PER_KB = 1024;
const BYTES_PER_MB = 1024 * 1024;

const TEXTS: Record<Language, Texts> = { vi: vietnamese, en: english };

/** The interface text in the current language. */
export const texts = computed(() => TEXTS[language.value]);

export function describeProblem(problem: Problem): string {
  // A page that is older than the server may not know its newest codes.
  return texts.value.problems[problem] ?? texts.value.problems.serverError;
}

export function describeDeviceType(deviceType: DeviceType): string {
  return texts.value.deviceTypes[deviceType] ?? texts.value.deviceTypes.other;
}

/** For example "iPhone · 731 204", so two people can compare their screens. */
export function describeDevice(device: Device): string {
  return `${describeDeviceType(device.deviceType)} · ${formatRoomId(device.roomId)}`;
}

export function describeOutgoing(outgoing: OutgoingFile): string {
  switch (outgoing.status) {
    case "waiting":
      return texts.value.waitingForReceiver;
    case "sending":
      return texts.value.sending(percent(outgoing.sentBytes, outgoing.size));
    case "done":
      return texts.value.sent;
    case "failed":
      return outgoing.error ? texts.value.sendErrors[outgoing.error] : "";
  }
}

export function describeIncoming(incoming: IncomingFile): string {
  switch (incoming.status) {
    case "offered":
      return texts.value.fileOffered;
    case "receiving":
      return texts.value.receiving(percent(incoming.receivedBytes, incoming.size));
    case "done":
      return texts.value.received;
    case "failed":
      return incoming.error ? texts.value.receiveErrors[incoming.error] : "";
  }
}

export function formatSize(bytes: number): string {
  if (bytes < BYTES_PER_KB) return `${bytes} B`;
  if (bytes < BYTES_PER_MB) return `${Math.round(bytes / BYTES_PER_KB)} KB`;
  return `${(bytes / BYTES_PER_MB).toLocaleString(language.value, { maximumFractionDigits: 1 })} MB`;
}

export function percent(part: number, total: number): number {
  return total === 0 ? 100 : Math.floor((part / total) * 100);
}
