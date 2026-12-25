import { nextTick } from "vue";

/** Moves focus to the target when the focused control is about to disappear, so keyboard users keep their place. */
export async function restoreFocus(targetId: string): Promise<void> {
  const hadFocus = document.activeElement !== document.body;
  await nextTick();
  if (hadFocus && document.activeElement === document.body) {
    const target = document.getElementById(targetId) ?? document.getElementById("panels");
    target?.focus({ preventScroll: true });
  }
}
