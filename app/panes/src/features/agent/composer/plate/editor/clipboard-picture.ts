import type { ClipboardEvent } from 'react'
import { readClipboardImages } from '@/features/agent/composer/attach/picker/plus-menu'
import { IS_LINUX } from '@/lib/shell/platform'
import { inShell } from '@/lib/ws/daemon/in-shell'

function isEmptyPasteEvent(event: ClipboardEvent): boolean {
  const clipboard = event.clipboardData
  if (!clipboard) return false
  if (clipboard.getData('text/plain')) return false
  return clipboard.items.length === 0 && clipboard.files.length === 0
}

export function readPictureFromClipboard(
  event: ClipboardEvent,
  attach: (files: File[]) => void,
): boolean {
  const onlyTheClipboardHoldsIt = IS_LINUX && inShell() && isEmptyPasteEvent(event)
  if (!onlyTheClipboardHoldsIt) return false
  event.preventDefault()
  void readClipboardImages().then(
    (files) => {
      if (files.length > 0) attach(files)
    },
    () => undefined,
  )
  return true
}
