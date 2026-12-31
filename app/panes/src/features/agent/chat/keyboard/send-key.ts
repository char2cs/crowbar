import type { KeyboardEvent } from 'react'
import { hasKeys } from '@/lib/interaction/has-keys'
import { isImeKey } from '@/lib/interaction/is-ime-key'

export const SEND_DOCUMENT_CHORD = 'mod+enter'

function isDesktopEnter(event: KeyboardEvent): boolean {
  return event.key === 'Enter' && hasKeys() && !isImeKey(event.nativeEvent)
}

export function isSendKey(event: KeyboardEvent): boolean {
  return isDesktopEnter(event) && !event.shiftKey
}

export function isPipSendKey(event: KeyboardEvent): boolean {
  return isDesktopEnter(event) && event.shiftKey && (event.metaKey || event.ctrlKey)
}
