const SHIFT_ENTER = '\x1b[13;2u'
const ALT_ENTER = '\x1b[13;3u'

export function resolveKeyOverride(event: KeyboardEvent): string | null {
  const plainKeydown = event.type === 'keydown' && !event.metaKey && !event.ctrlKey
  if (!plainKeydown || event.key !== 'Enter') return null
  if (event.shiftKey) return SHIFT_ENTER
  if (event.altKey) return ALT_ENTER
  return null
}
