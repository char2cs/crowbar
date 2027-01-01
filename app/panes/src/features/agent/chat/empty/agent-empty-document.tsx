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
import { tellMessageBoxRoom } from '@/features/agent/chat/dock/message-box-room'
import { keepCaretInView } from '@/features/agent/lib/keep-caret-in-view'
import { isPhone } from '@/lib/shell/platform'

const FIRST_LINE_TOP_PX = 88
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

function lastLineTop(doc: HTMLElement, headerClearancePx = 0): number {
  const editable = doc.querySelector<HTMLElement>('[data-slate-editor]')
  const last = editable?.lastElementChild
  if (!last || !editable?.textContent) return FIRST_LINE_TOP_PX + headerClearancePx
  const placeholder = editable.querySelector('[data-slate-placeholder]')
  const bottom = Math.max(
    last.getBoundingClientRect().bottom,
    placeholder?.getBoundingClientRect().bottom ?? 0,
  )
  return bottom - doc.getBoundingClientRect().top
}

interface HandlePlacement {
  docRef: RefObject<HTMLDivElement | null>
  headerClearancePx: number
  isFixed: boolean
}

function watchText(doc: HTMLElement, onResize: () => void) {
  const observer = new ResizeObserver(onResize)
  observer.observe(doc)
  for (const content of doc.children) observer.observe(content)
  return () => observer.disconnect()
}

function useTextResize(
  docRef: RefObject<HTMLDivElement | null>,
  onResize: (doc: HTMLElement) => void,
) {
  const onTextResize = useEffectEvent(onResize)
  useEffect(() => {
    const doc = docRef.current
    return doc ? watchText(doc, () => onTextResize(doc)) : undefined
  }, [docRef])
}

function useHandlePlacement({ docRef, headerClearancePx, isFixed }: HandlePlacement) {
  const handleRef = useRef<HTMLDivElement>(null)

  const place = useCallback(() => {
    const doc = docRef.current
    const handle = handleRef.current
    if (!doc || !handle) return
    if (isFixed) return void handle.style.removeProperty('transform')
    const top = lastLineTop(doc, headerClearancePx)
    handle.style.transform = `translateY(${Math.round(top + HANDLE_LEAD)}px)`
  }, [docRef, headerClearancePx, isFixed])

  useLayoutEffect(place)

  const onSelectionChange = useEffectEvent(() => {
    if (isFixed) return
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

  useTextResize(docRef, (doc) => (isFixed ? keepCaretInView(doc) : place()))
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

function holdHandle(held: RefObject<HTMLDivElement | null>, handle: HTMLDivElement): () => void {
  held.current = handle
  const forgetRoom = tellMessageBoxRoom(handle)
  return () => {
    held.current = null
    forgetRoom?.()
  }
}

export function AgentEmptyDocument(props: AgentEmptyDocumentProps) {
  const { docRef, headerClearancePx = 0, banner, ref } = props
  const touch = isPhone()
  const handleRef = useHandlePlacement({ docRef, headerClearancePx, isFixed: touch })

  const attach = useCallback((handle: HTMLDivElement) => holdHandle(handleRef, handle), [handleRef])

  useImperativeHandle(
    ref,
    () => ({
      getHandleRect: () => handleRef.current?.getBoundingClientRect() ?? null,
    }),
    [handleRef],
  )

  return (
    <div ref={attach} className="dochandle" data-touch={touch || undefined}>
      <div className="inner">
        {banner ? <div className="banner">{banner}</div> : <DocumentControls {...props} />}
      </div>
    </div>
  )
}
