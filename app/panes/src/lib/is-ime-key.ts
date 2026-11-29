const IME_KEY_CODE = 229

// PLATFORM: webkit ends a composition before the key that ended it, which then only has this code.
export function isImeKey(event: Pick<KeyboardEvent, 'isComposing' | 'keyCode'>): boolean {
  return event.isComposing || event.keyCode === IME_KEY_CODE
}
