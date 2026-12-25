/** Keeps the screen on, because a locked phone loses the connection. */
export class ScreenWakeLock {
  private wanted = false;
  private lock: WakeLockSentinel | null = null;

  constructor(private readonly onAvailabilityChange: (available: boolean) => void) {}

  start(): void {
    if (this.wanted) return;
    this.wanted = true;
    // The browser releases the lock whenever the page is hidden.
    document.addEventListener("visibilitychange", this.acquire);
    void this.acquire();
  }

  stop(): void {
    this.wanted = false;
    document.removeEventListener("visibilitychange", this.acquire);
    this.release();
  }

  private readonly acquire = async (): Promise<void> => {
    if (document.visibilityState !== "visible") return;
    try {
      // Undefined on pages opened over plain HTTP.
      const lock = await navigator.wakeLock.request("screen");
      this.release();
      this.lock = lock;
      if (!this.wanted) this.release();
      else this.onAvailabilityChange(true);
    } catch {
      if (this.wanted) this.onAvailabilityChange(false);
    }
  };

  private release(): void {
    void this.lock?.release();
    this.lock = null;
  }
}
