export const MENU_LABEL = 'Add to this message'
import type { KeyboardEvent } from 'react'
import { IS_MAC } from '@/lib/shell/platform'

export const ATTACH_SHORTCUT_LABEL = IS_MAC ? '⌘U' : 'Ctrl+U'
export const PASTE_SHORTCUT_LABEL = IS_MAC ? '⌘V' : 'Ctrl+V'

export function isAttachShortcut(
  event: Pick<KeyboardEvent, 'key' | 'metaKey' | 'ctrlKey' | 'shiftKey' | 'altKey'>,
): boolean {
  const modifier = IS_MAC ? event.metaKey && !event.ctrlKey : event.ctrlKey && !event.metaKey
  return modifier && !event.shiftKey && !event.altKey && event.key.toLowerCase() === 'u'
}

export async function readClipboardImages(): Promise<File[]> {
  const items = await navigator.clipboard.read()
  const files = await Promise.all(
    items.map(async (item) => {
      const type = item.types.find((candidate) => candidate.startsWith('image/'))
      if (!type) return null
      const blob = await item.getType(type)
      return new File([blob], `pasted-image.${type.slice('image/'.length)}`, { type })
    }),
  )
  return files.filter((file): file is File => file !== null)
}
