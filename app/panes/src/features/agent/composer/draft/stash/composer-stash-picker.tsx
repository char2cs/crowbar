import {
  useEffect,
  useEffectEvent,
  useLayoutEffect,
  useRef,
  type KeyboardEvent,
  type RefObject,
} from 'react'
import type { PromptStash } from '@/features/agent/composer/draft/stash/prompt-stash'

interface ComposerStashPickerProps {
  items: PromptStash[]
  onSelect: (item: PromptStash) => void
  onClose: () => void
  onFocusLost: () => void
}

const SUMMARY_CHARS = 96
const HEADING_PREFIX = /^#{1,6}\s+/

function summary(markdown: string): string {
  const firstContentLine = markdown
    .split('\n')
    .map((line) => line.trim())
    .find(Boolean)
  return (firstContentLine ?? 'Untitled draft').replace(HEADING_PREFIX, '').slice(0, SUMMARY_CHARS)
}

function savedLabel(createdAt: string): string {
  const date = new Date(createdAt)
  return Number.isFinite(date.getTime())
    ? date.toLocaleString(undefined, { dateStyle: 'short', timeStyle: 'short' })
    : 'Saved draft'
}

function useHeldFocus(
  listRef: RefObject<HTMLDivElement | null>,
  { items, onClose, onFocusLost }: Omit<ComposerStashPickerProps, 'onSelect'>,
) {
  const leave = useEffectEvent(onFocusLost)
  const follow = useEffectEvent(() => {
    if (items.length === 0) {
      onFocusLost()
      return onClose()
    }
    if (document.activeElement !== document.body) return
    listRef.current?.querySelector<HTMLButtonElement>('button')?.focus()
  })

  useEffect(() => {
    listRef.current?.querySelector<HTMLButtonElement>('button')?.focus()
  }, [listRef])
  useLayoutEffect(() => {
    const list = listRef.current
    return () => {
      if (list?.contains(document.activeElement)) leave()
    }
  }, [listRef])
  useLayoutEffect(() => follow(), [items])
}

export function ComposerStashPicker({
  items,
  onSelect,
  onClose,
  onFocusLost,
}: ComposerStashPickerProps) {
  const listRef = useRef<HTMLDivElement>(null)
  useHeldFocus(listRef, { items, onClose, onFocusLost })
  const closeOnEscape = (event: KeyboardEvent) => {
    if (event.key !== 'Escape') return
    event.preventDefault()
    onClose()
  }

  return (
    <div
      ref={listRef}
      className="stash-picker"
      role="menu"
      aria-label="Stashed prompts"
      onKeyDown={closeOnEscape}
    >
      <div className="stash-picker-title">Restore a stashed prompt</div>
      {items.map((item) => (
        <button
          key={item.id}
          type="button"
          role="menuitem"
          className="stash-picker-item"
          onMouseDown={(event) => event.preventDefault()}
          onClick={() => onSelect(item)}
        >
          <span className="stash-picker-summary">{summary(item.markdown)}</span>
          <span className="stash-picker-time">{savedLabel(item.createdAt)}</span>
        </button>
      ))}
    </div>
  )
}
