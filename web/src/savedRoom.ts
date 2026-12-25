const STORAGE_KEY = "instasend.room";

export interface HostedRoom {
  /** Secret that lets only this tab take its room back. */
  token: string;
  password: string;
}

/**
 * Remembers the room of this tab, so a reload keeps the same code.
 * Storage can be turned off in the browser. Then a reload gets a new code.
 */
export const savedRoom = {
  load(): HostedRoom | null {
    try {
      const saved: unknown = JSON.parse(sessionStorage.getItem(STORAGE_KEY) ?? "null");
      return isHostedRoom(saved) ? saved : null;
    } catch {
      return null;
    }
  },

  save(room: HostedRoom): void {
    try {
      sessionStorage.setItem(STORAGE_KEY, JSON.stringify(room));
    } catch {
      // The app still works without it.
    }
  },

  clear(): void {
    try {
      sessionStorage.removeItem(STORAGE_KEY);
    } catch {
      // Nothing was saved.
    }
  },
};

function isHostedRoom(value: unknown): value is HostedRoom {
  if (typeof value !== "object" || value === null) return false;
  const { token, password } = value as Partial<HostedRoom>;
  return typeof token === "string" && token !== "" && typeof password === "string";
}
