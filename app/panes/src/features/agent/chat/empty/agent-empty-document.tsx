import {
  useCallback,
  useEffect,
  useEffectEvent,
  useImperativeHandle,
  useLayoutEffect,
  useRef,
} from 'react'
import type { ReactNode, Ref, RefObject } from 'react'
import { SEND_DOCUMENT_CHORD } from '@/features/agent/chat/keyboard/send-key'
import { formatChord } from '@/features/keymaps/lib/chord'
import { ComposerActionButton } from '@/features/agent/composer/field/composer-action-button'
import type { AgentEmptyDocumentHandle } from '@/features/agent/chat/empty/agent-empty-document-handle'
import { keepCaretInView } from '@/features/agent/lib/keep-caret-in-view'
import { isCoarsePointer, useCoarsePointer } from '@/lib/interaction/coarse-pointer'

const FIRST_LINE_TOP_PX = 88
const TOUCH_FIRST_LINE_TOP_PX = 68
const HANDLE_LEAD = 4

interface AgentEmptyDocumentProps {
  docRef: RefObject<HTMLDivElement | null>
  hasText: boolean
  onSubmit: () => void
  controls: ReactNode
  attach: ReactNode
  working?: boolean
  takesMidTurn?: boolean
  canStop?: boolean
  sending: boolean
  locked?: boolean
  sendBlockedReason?: string
  onStop?: () => void
  headerClearancePx?: number
  banner?: ReactNode
  ref?: Ref<AgentEmptyDocumentHandle>
}

function firstLineTop(headerClearancePx: number): number {
  const top = isCoarsePointer() ? TOUCH_FIRST_LINE_TOP_PX : FIRST_LINE_TOP_PX
  return top + headerClearancePx
}

function lastLineTop(doc: HTMLElement, headerClearancePx = 0): number {
  const editable = doc.querySelector<HTMLElement>('[data-slate-editor]')
  const last = editable?.lastElementChild
  if (!last || !editable?.textContent) return firstLineTop(headerClearancePx)
  const placeholder = editable.querySelector('[data-slate-placeholder]')
  const bottom = Math.max(
    last.getBoundingClientRect().bottom,
    placeholder?.getBoundingClientRect().bottom ?? 0,
  )
  return bottom - doc.getBoundingClientRect().top
}

function useHandlePlacement(docRef: RefObject<HTMLDivElement | null>, headerClearancePx: number) {
  const handleRef = useRef<HTMLDivElement>(null)

  const place = useCallback(() => {
    const doc = docRef.current
    const handle = handleRef.current
    if (!doc || !handle) return
    const top = lastLineTop(doc, headerClearancePx)
    handle.style.transform = `translateY(${Math.round(top + HANDLE_LEAD)}px)`
  }, [docRef, headerClearancePx])

  useLayoutEffect(place)

  const onSelectionChange = useEffectEvent(() => {
    const selection = document.getSelection()
    const doc = docRef.current
    const anchor = selection?.anchorNode
    if (!anchor || !doc?.contains(anchor)) return
    place()
    const scroller = doc.closest<HTMLElement>('.docwrap')
    const handle = handleRef.current
    const followsCaret = selection.isCollapsed && scroller && handle
    if (!followsCaret) return
    keepCaretInView(scroller, HANDLE_LEAD + handle.getBoundingClientRect().height)
  })
  useEffect(() => {
    document.addEventListener('selectionchange', onSelectionChange)
    return () => document.removeEventListener('selectionchange', onSelectionChange)
  }, [])
  return handleRef
}

function DocumentControls({
  controls,
  attach,
  hasText,
  working = false,
  takesMidTurn,
  canStop = false,
  sending,
  locked = false,
  sendBlockedReason,
  onSubmit,
  onStop,
}: AgentEmptyDocumentProps) {
  return (
    <div className="grp">
      <span className="side">{controls}</span>
      <span className="side">
        {attach}
        <ComposerActionButton
          sendKeys={formatChord(SEND_DOCUMENT_CHORD)}
          hasText={hasText && !locked}
          working={working}
          takesMidTurn={takesMidTurn}
          canStop={canStop}
          sending={sending || locked}
          sendBlockedReason={sendBlockedReason}
          onSend={onSubmit}
          onStop={onStop}
        />
      </span>
    </div>
  )
}

export function AgentEmptyDocument(props: AgentEmptyDocumentProps) {
  const { docRef, headerClearancePx = 0, banner, ref } = props
  const handleRef = useHandlePlacement(docRef, headerClearancePx)
  const touch = useCoarsePointer()

  useImperativeHandle(
    ref,
    () => ({
      getHandleRect: () => handleRef.current?.getBoundingClientRect() ?? null,
    }),
    [handleRef],
  )

  return (
    <div ref={handleRef} className="dochandle" data-touch={touch || undefined}>
      <div className="inner">
        {banner ? <div className="banner">{banner}</div> : <DocumentControls {...props} />}
      </div>
    </div>
  )
}
