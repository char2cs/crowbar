import { useEffect, useEffectEvent, type RefObject } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/composer/use-keyboard-target.ts
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import { IS_MOBILE } from '@/lib/bridge/platform'
=======
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import { IS_MOBILE } from '@/lib/bridge/platform'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/field/use-keyboard-target.ts

const TAKES_KEYS =
  'input, textarea, select, button, a[href], [role], [contenteditable="true"], [contenteditable="true"] *'

function holdsKeys(active: Element | null): boolean {
  return !!active && active !== document.body && active.matches(TAKES_KEYS)
}

function restsOnNothing(): boolean {
  const active = document.activeElement
  const unfocused = !active || active === document.body
  const selecting = document.getSelection()?.isCollapsed === false
  return unfocused && !selecting
}

function isPaste(event: KeyboardEvent): boolean {
  const mod = event.metaKey || event.ctrlKey
  return mod && !event.altKey && event.key.toLowerCase() === 'v'
}

function isTyping(event: KeyboardEvent): boolean {
  const chord = event.metaKey || event.ctrlKey || event.altKey
  return !chord && !event.isComposing && event.key.length === 1
}

function watchHandOffs(signal: AbortSignal, afterPress: () => void, handedOver: () => void) {
  let pressedAway = false
  const pressed = () => (pressedAway ||= !document.hasFocus())
  const forget = () => (pressedAway = false)
  const focused = () => {
    const arrive = pressedAway ? afterPress : handedOver
    forget()
    arrive()
  }
  window.addEventListener('pointerdown', pressed, { signal, capture: true })
  window.addEventListener('blur', forget, { signal })
  window.addEventListener('focus', focused, { signal })
}

export function useKeyboardTarget(target: RefObject<ChatMarkdownEditorHandle | null> | null) {
  const onKey = useEffectEvent((event: KeyboardEvent) => {
    const editor = target?.current
    const keyIsTaken = event.defaultPrevented || holdsKeys(document.activeElement)
    if (!editor || keyIsTaken) return
    if (isPaste(event)) return editor.focus()
    if (!isTyping(event)) return
    event.preventDefault()
    editor.typeIn(event.key)
  })
  const takeKeys = useEffectEvent(() => {
    if (document.hasFocus() && restsOnNothing()) target?.current?.focus()
  })
  const takeHandedKeys = useEffectEvent(() => {
    const editor = target?.current
    if (editor?.holdsFocus() && document.hasFocus()) return editor.focus()
    takeKeys()
  })
  useEffect(() => {
    if (!target || IS_MOBILE) return
    takeKeys()
    const listening = new AbortController()
    window.addEventListener('keydown', (event) => onKey(event), { signal: listening.signal })
    window.addEventListener('click', () => takeKeys(), { signal: listening.signal })
    watchHandOffs(
      listening.signal,
      () => takeKeys(),
      () => takeHandedKeys(),
    )
    return () => listening.abort()
  }, [target])
}
