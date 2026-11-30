import { useSyncExternalStore } from 'react'

function subscribe(changed: () => void) {
  window.addEventListener('focus', changed)
  window.addEventListener('blur', changed)
  return () => {
    window.removeEventListener('focus', changed)
    window.removeEventListener('blur', changed)
  }
}

function read() {
  return document.hasFocus()
}

export function usePageHasKeyboard(): boolean {
  return useSyncExternalStore(subscribe, read)
}
