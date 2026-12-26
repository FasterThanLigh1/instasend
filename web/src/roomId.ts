const GROUP_DIGITS = 3;

/** Splits an ID into two groups, which are easier to compare: "731 204". */
export function formatRoomId(roomId: string): string {
  return `${roomId.slice(0, GROUP_DIGITS)} ${roomId.slice(GROUP_DIGITS)}`;
}
