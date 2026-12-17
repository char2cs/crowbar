import {
  useCallback,
  useEffect,
  useEffectEvent,
  useImperativeHandle,
  useLayoutEffect,
  useRef,
} from 'react'
import type { ReactNode, Ref, RefObject } from 'react'
import { ComposerActionButton } from '@/features/agent/composer/composer-action-button'
import { keepCaretInView } from '@/features/agent/lib/keep-caret-in-view'
import { IS_MOBILE } from '@/utils/platform'

const FIRST_LINE_TOP_PX = IS_MOBILE ? 30 : 48
const UNDER_HEADER_PX = IS_MOBILE ? 38 : 40

function firstLineTop(headerClearancePx: number): number {
  return FIRST_LINE_TOP_PX + headerClearancePx + UNDER_HEADER_PX
}
const HANDLE_LEAD = 4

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

export interface AgentEmptyDocumentHandle {
  getHandleRect: () => DOMRect | null
}

export interface AgentEmptyDocumentProps {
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

export function AgentEmptyDocument({
  docRef,
  hasText,
  onSubmit,
  controls,
  attach,
  working = false,
  canStop = false,
  sending,
  locked = false,
  sendBlockedReason,
  onStop,
  headerClearancePx = 0,
  banner,
  ref,
}: AgentEmptyDocumentProps) {
  const handleRef = useRef<HTMLDivElement>(null)

  useImperativeHandle(
    ref,
    () => ({
      getHandleRect: () => handleRef.current?.getBoundingClientRect() ?? null,
    }),
    [],
  )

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
    if (!selection.isCollapsed || !scroller || !handle) return
    keepCaretInView(scroller, HANDLE_LEAD + handle.getBoundingClientRect().height)
  })
  useEffect(() => {
    document.addEventListener('selectionchange', onSelectionChange)
    return () => document.removeEventListener('selectionchange', onSelectionChange)
  }, [])

  return (
    <div ref={handleRef} className="dochandle" data-touch={IS_MOBILE || undefined}>
      <div className="inner">
        {banner ? (
          <div className="banner">{banner}</div>
        ) : (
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
        )}
      </div>
    </div>
  )
}
