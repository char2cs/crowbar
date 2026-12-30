import type { KeyboardEvent } from 'react'
import { isImeKey } from '@/lib/interaction/is-ime-key'
import { isCoarsePointer } from '@/lib/interaction/coarse-pointer'
import { hasDeviceTrait } from '@/lib/shell/device-traits'

export const SEND_DOCUMENT_CHORD = 'mod+enter'

function hasKeys(): boolean {
  return !isCoarsePointer() || hasDeviceTrait('hardwareKeyboard')
}

function isDesktopEnter(event: KeyboardEvent): boolean {
  return event.key === 'Enter' && hasKeys() && !isImeKey(event.nativeEvent)
}

export function isSendKey(event: KeyboardEvent): boolean {
  return isDesktopEnter(event) && !event.shiftKey
}

export function isPipSendKey(event: KeyboardEvent): boolean {
  return isDesktopEnter(event) && event.shiftKey && (event.metaKey || event.ctrlKey)
}
