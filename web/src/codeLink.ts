export interface RoomCode {
  roomId: string;
  password: string;
}

const CODE_HASH_PATTERN = /^#(\d{6})-([A-Z2-9]{6})$/;

/** The code goes after "#", which browsers never send to the server. */
export function createCodeLink(origin: string, code: RoomCode): string {
  return `${origin}/#${code.roomId}-${code.password}`;
}

/** Returns null when the hash holds no code. */
export function readCodeHash(hash: string): RoomCode | null {
  const match = CODE_HASH_PATTERN.exec(hash);
  return match && { roomId: match[1], password: match[2] };
}
