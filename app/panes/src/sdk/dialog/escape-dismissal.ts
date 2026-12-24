const DIALOG_PANE_PREFIX = 'modal:'
const DISMISS_KEY = 'Escape'
const KEY_EVENT = 'keydown'
const COMPOSING_KEY_CODE = 229

function asksDismissal(event: KeyboardEvent): boolean {
  if (event.defaultPrevented || event.isComposing) return false
  return event.key === DISMISS_KEY && event.keyCode !== COMPOSING_KEY_CODE
}

export function dialogEscape(ask: () => void): (paneId: string) => void {
  const decide = (event: KeyboardEvent) => {
    if (asksDismissal(event)) ask()
  }
  const decideLast = () => {
    window.removeEventListener(KEY_EVENT, decide)
    window.addEventListener(KEY_EVENT, decide, { once: true })
  }
  return (paneId) => {
    if (paneId.startsWith(DIALOG_PANE_PREFIX)) window.addEventListener(KEY_EVENT, decideLast, true)
  }
}
