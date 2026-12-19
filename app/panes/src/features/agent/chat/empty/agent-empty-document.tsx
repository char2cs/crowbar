import {
  useCallback,
  useEffect,
  useEffectEvent,
  useImperativeHandle,
  useLayoutEffect,
  useRef,
} from 'react'
import type { ReactNode, Ref, RefObject } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/chat/agent-empty-document.tsx
import { ComposerActionButton } from '@/features/agent/composer/field/composer-action-button'
import type { AgentEmptyDocumentHandle } from '@/features/agent/chat/empty/agent-empty-document-handle'
import { IS_MOBILE } from '@/lib/bridge/platform'
=======
import { ComposerActionButton } from '@/features/agent/composer/field/composer-action-button'
import type { AgentEmptyDocumentHandle } from '@/features/agent/chat/empty/agent-empty-document-handle'
import { IS_MOBILE } from '@/lib/bridge/platform'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/chat/empty/agent-empty-document.tsx

const MOBILE_FIRST_LINE_OFFSET_PX = 68
const DESKTOP_FIRST_LINE_OFFSET_PX = 88
const HANDLE_LEAD = 4

interface AgentEmptyDocumentProps {
  docRef: RefObject<HTMLDivElement | null>
  hasText: boolean
  onSubmit: () => void
  controls: ReactNode
  attach: ReactNode
  working?: boolean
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
  const offset = IS_MOBILE ? MOBILE_FIRST_LINE_OFFSET_PX : DESKTOP_FIRST_LINE_OFFSET_PX
  return offset + headerClearancePx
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
    const anchor = document.getSelection()?.anchorNode ?? null
    if (!anchor || !docRef.current?.contains(anchor)) return
    place()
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
          hasText={hasText && !locked}
          working={working}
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

  useImperativeHandle(
    ref,
    () => ({
      getHandleRect: () => handleRef.current?.getBoundingClientRect() ?? null,
    }),
    [handleRef],
  )

  return (
    <div ref={handleRef} className="dochandle" data-touch={IS_MOBILE || undefined}>
      <div className="inner">
        {banner ? <div className="banner">{banner}</div> : <DocumentControls {...props} />}
      </div>
    </div>
  )
}
