/** Shows a number on the app icon, or nothing for 0. Not every platform supports that. */
export async function showBadge(count: number): Promise<void> {
  if (!('setAppBadge' in navigator)) return
  try {
    await (count > 0 ? navigator.setAppBadge(count) : navigator.clearAppBadge())
  } catch {
    // e.g. iOS without permission for notifications
  }
}
