const DIALOG_PANE_PREFIX = 'modal:'
const DISMISS_KEY = 'Escape'
const COMPOSING_KEY_CODE = 229

export function isDialogPane(paneId: string): boolean {
  return paneId.startsWith(DIALOG_PANE_PREFIX)
}

export function asksDismissal(event: KeyboardEvent): boolean {
  if (event.defaultPrevented || event.isComposing) return false
  return event.key === DISMISS_KEY && event.keyCode !== COMPOSING_KEY_CODE
}
