import type { KeyboardEvent } from 'react'
import { isImeKey } from '@/lib/keyboard/is-ime-key'
import { IS_MOBILE } from '@/lib/bridge/platform'

export function isSendKey(event: KeyboardEvent): boolean {
  return event.key === 'Enter' && !IS_MOBILE && !event.shiftKey && !isImeKey(event.nativeEvent)
}
