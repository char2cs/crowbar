import type { KeyboardEvent } from 'react'
import { isImeKey } from '@/lib/interaction/is-ime-key'
import { IS_MOBILE } from '@/lib/shell/platform'

export function isSendKey(event: KeyboardEvent): boolean {
  return event.key === 'Enter' && !IS_MOBILE && !event.shiftKey && !isImeKey(event.nativeEvent)
}
