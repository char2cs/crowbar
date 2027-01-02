import { useEffect, useMemo, useRef, type RefObject } from 'react'
import type { Value } from 'platejs'
import { Plate, PlateContent, usePlateEditor, type PlateEditor } from 'platejs/react'
import { chatComposerPlugins } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
import { chatMarkdownToReading } from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import {
  FRESH_CURSOR,
  openDiagramFence,
  parseStreamingMarkdown,
} from '@/features/agent/transcript/plate/stream/streaming-markdown-parse'
import type { StreamCursor } from '@/features/agent/transcript/plate/stream/stream-cursor'
import { CHAT_PROSE_STYLE } from '@/features/agent/transcript/plate/message/chat-prose-style'
import { StreamingFenceContext } from '@/features/agent/transcript/plate/stream/streaming-fence'
import { applyStreamedValue } from '@/features/agent/transcript/plate/stream/streaming-value-patch'
import { markEnd, markStart } from '@/lib/perf/instrumentation'
import { cn } from '@/lib/styling/class-names'

interface MarkdownMessageProps {
  children: string
  settled?: boolean
  className?: string
}

function useStreamedEditor(children: string) {
  const initialValueRef = useRef<Value | undefined>(undefined)
  const appliedChildrenRef = useRef(children)
  const cursorRef = useRef<StreamCursor>(FRESH_CURSOR)
  initialValueRef.current ??= chatMarkdownToReading(children)

  const editor = usePlateEditor(
    { plugins: chatComposerPlugins, value: initialValueRef.current },
    [],
  )

  useEffect(() => {
    markStart('chat.stream.token')
    if (children !== appliedChildrenRef.current) applyStep(editor, children, cursorRef)
    appliedChildrenRef.current = children
    const raf = requestAnimationFrame(() => markEnd('chat.stream.token'))
    return () => cancelAnimationFrame(raf)
  }, [children, editor])

  return { editor, cursorRef }
}

function applyStep(editor: PlateEditor, children: string, cursorRef: RefObject<StreamCursor>) {
  const step = parseStreamingMarkdown(
    children,
    cursorRef.current,
    editor.children as Value,
    chatMarkdownToReading,
  )
  cursorRef.current = step.cursor
  applyStreamedValue(editor, step.value)
}

export function MarkdownMessage({ children, settled = false, className }: MarkdownMessageProps) {
  const { editor, cursorRef } = useStreamedEditor(children)
  const openFence = useMemo(() => {
    const cursor = cursorRef.current
    return openDiagramFence(children, children.startsWith(cursor.prefix) ? cursor.offset : 0)
  }, [children, cursorRef])
  const live = !settled
  const fence = useMemo(() => ({ live, openFence }), [live, openFence])

  return (
    <StreamingFenceContext.Provider value={fence}>
      <Plate editor={editor} readOnly>
        <PlateContent
          readOnly
          tabIndex={-1}
          style={CHAT_PROSE_STYLE}
          className={cn('agent-prose', className)}
          data-selectable
        />
      </Plate>
    </StreamingFenceContext.Provider>
  )
}
