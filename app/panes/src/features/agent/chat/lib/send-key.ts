import type { KeyboardEvent } from 'react'
import { isImeKey } from '@/lib/is-ime-key'
import { IS_MOBILE } from '@/utils/platform'

function isDesktopEnter(event: KeyboardEvent): boolean {
  return event.key === 'Enter' && !IS_MOBILE && !isImeKey(event.nativeEvent)
}

export function isSendKey(event: KeyboardEvent): boolean {
  return isDesktopEnter(event) && !event.shiftKey
}

export function isPipSendKey(event: KeyboardEvent): boolean {
  return isDesktopEnter(event) && event.shiftKey && (event.metaKey || event.ctrlKey)
}
