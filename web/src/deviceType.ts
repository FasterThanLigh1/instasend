/** Matches deviceTypes in server/signaling/messages.go. */
export type DeviceType = "iphone" | "ipad" | "android" | "mac" | "windows" | "linux" | "other";

export function detectDeviceType({ userAgent, maxTouchPoints }: Pick<Navigator, "userAgent" | "maxTouchPoints">): DeviceType {
  if (/iPhone|iPod/.test(userAgent)) return "iphone";
  if (userAgent.includes("iPad")) return "ipad";
  if (userAgent.includes("Android")) return "android";
  // Safari on iPad says it is a Mac, but no Mac has a touch screen.
  if (userAgent.includes("Macintosh")) return maxTouchPoints > 1 ? "ipad" : "mac";
  if (userAgent.includes("Windows")) return "windows";
  if (userAgent.includes("Linux")) return "linux";
  return "other";
}
