import type { KeyboardEvent } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/chat/lib/composer-keys.ts
import type { PickerItem } from '@/features/agent/composer/draft/stash/picker-item'
import { matchesPromptStashShortcut } from '@/features/agent/composer/draft/stash/prompt-stash-persistence'
import type { CaretEdges } from '@/features/agent/composer/plate/move/caret-edges'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import { isSendKey } from '@/features/agent/chat/key/send-key'
import { isImeKey } from '@/lib/keyboard/is-ime-key'
=======
import type { PickerItem } from '@/features/agent/composer/draft/stash/picker-item'
import { matchesPromptStashShortcut } from '@/features/agent/composer/draft/stash/prompt-stash-persistence'
import type { CaretEdges } from '@/features/agent/composer/plate/move/caret-edges'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import { isSendKey } from '@/features/agent/chat/key/send-key'
import { isImeKey } from '@/lib/keyboard/is-ime-key'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/chat/key/composer-keys.ts

interface ComposerKeyTargets {
  slash: {
    open: boolean
    items: PickerItem[]
    highlighted?: PickerItem
    close: () => void
    move: (direction: 1 | -1) => void
  }
  history: {
    recallOlder: (current: string) => string | undefined
    recallNewer: () => string | undefined
    searchOlder: (typed: string) => string | undefined
  }
  canStop: boolean
  stop: () => void
  retract: () => boolean
  stashOrRestore: (markdown: string) => void
  selectSlashItem: (item: PickerItem) => void
  send: (markdown: string) => void
  enterSends: boolean
  recall: (text: string) => void
}

interface KeyContext {
  targets: ComposerKeyTargets
  event: KeyboardEvent<HTMLDivElement>
  readMarkdown: () => string
  caret: CaretEdges
  shape: ComposerShape
}

const ESCAPE = 'Escape'
const ARROW_DOWN = 'ArrowDown'
const ARROW_UP = 'ArrowUp'

function stashKey({ targets, event, readMarkdown }: KeyContext): boolean {
  if (!matchesPromptStashShortcut(event)) return false
  event.preventDefault()
  event.stopPropagation()
  targets.stashOrRestore(readMarkdown())
  return true
}

function closeSlash(targets: ComposerKeyTargets): boolean {
  targets.slash.close()
  return true
}

function stopUnlessRetracted(targets: ComposerKeyTargets, shape: ComposerShape): boolean {
  const retracted = shape.empty && targets.retract()
  if (retracted) return true
  if (!targets.canStop) return false
  targets.stop()
  return true
}

function escapeKey({ targets, event, shape }: KeyContext): boolean {
  if (event.key !== ESCAPE) return false
  const consumed = targets.slash.open ? closeSlash(targets) : stopUnlessRetracted(targets, shape)
  if (consumed) event.preventDefault()
  return true
}

function slashArrowKey({ targets, event }: KeyContext): boolean {
  const { slash } = targets
  const arrow = event.key === ARROW_DOWN || event.key === ARROW_UP
  const navigating = slash.open && slash.items.length > 0 && arrow
  if (!navigating) return false
  event.preventDefault()
  slash.move(event.key === ARROW_DOWN ? 1 : -1)
  return true
}

function slashTabKey({ targets, event }: KeyContext): boolean {
  const { highlighted } = targets.slash
  const tabbing = event.key === 'Tab' && !event.shiftKey
  if (!tabbing || !highlighted) return false
  event.preventDefault()
  targets.selectSlashItem(highlighted)
  return true
}

function sendKey({ targets, event, readMarkdown }: KeyContext): boolean {
  const { highlighted } = targets.slash
  const plainEnter = !event.metaKey && !event.ctrlKey
  const sends = targets.enterSends || !plainEnter || Boolean(highlighted)
  if (!isSendKey(event) || !sends) return false
  event.preventDefault()
  const draft = readMarkdown()
  const typedInFull =
    highlighted?.insertText.startsWith('/') && draft.trim() === highlighted.insertText.trim()
  if (highlighted && !typedInFull) {
    targets.selectSlashItem(highlighted)
    return true
  }
  targets.send(draft)
  return true
}

function searchHistoryKey({ targets, event, readMarkdown }: KeyContext): boolean {
  const ctrlR = event.key === 'r' && event.ctrlKey && !event.metaKey && !event.altKey
  if (!ctrlR || event.shiftKey) return false
  event.preventDefault()
  const found = targets.history.searchOlder(readMarkdown())
  if (found !== undefined) targets.recall(found)
  return true
}

function recalledHistory({ targets, event, caret, readMarkdown }: KeyContext): string | undefined {
  if (event.key === ARROW_UP && caret.atStart) return targets.history.recallOlder(readMarkdown())
  if (event.key === ARROW_DOWN && caret.atEnd) return targets.history.recallNewer()
  return undefined
}

function recallKey(ctx: KeyContext): boolean {
  const { targets, event } = ctx
  const plain = !event.shiftKey && !event.metaKey && !event.ctrlKey && !event.altKey
  if (targets.slash.open || !plain) return false
  const recalled = recalledHistory(ctx)
  if (recalled === undefined) return false
  event.preventDefault()
  targets.recall(recalled)
  return true
}

const KEY_HANDLERS = [
  stashKey,
  escapeKey,
  slashArrowKey,
  slashTabKey,
  sendKey,
  searchHistoryKey,
  recallKey,
]

export function handleComposerKey(ctx: KeyContext) {
  if (isImeKey(ctx.event.nativeEvent)) return
  KEY_HANDLERS.some((handle) => handle(ctx))
}
