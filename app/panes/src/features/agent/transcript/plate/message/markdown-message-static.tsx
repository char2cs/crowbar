import { useMemo, useState, useSyncExternalStore } from 'react'
import type { Value } from 'platejs'
import { createStaticEditor, PlateStatic } from 'platejs/static'

<<<<<<< HEAD:app/panes/src/features/agent/transcript/plate/markdown-message-static.tsx
import { chatComposerPluginsStatic } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
import { chatMarkdownToValue } from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { CHAT_PROSE_STYLE } from '@/features/agent/transcript/plate/message/chat-prose-style'
import { StreamingFenceContext } from '@/features/agent/transcript/plate/stream/streaming-fence'
import { openDiagramFence } from '@/features/agent/transcript/plate/stream/streaming-markdown-parse'
import { onGrammarReady, readyLanguageIds } from '@/features/editor/lib/grammar/shiki-grammars'
import { cn } from '@/lib/styling/class-names'
=======
import { chatComposerPluginsStatic } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
import { chatMarkdownToValue } from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { CHAT_PROSE_STYLE } from '@/features/agent/transcript/plate/message/chat-prose-style'
import { StreamingFenceContext } from '@/features/agent/transcript/plate/stream/streaming-fence'
import { openDiagramFence } from '@/features/agent/transcript/plate/stream/streaming-markdown-parse'
import { onGrammarReady, readyLanguageIds } from '@/features/editor/lib/grammar/shiki-grammars'
import { cn } from '@/lib/styling/class-names'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/transcript/plate/message/markdown-message-static.tsx

interface MarkdownMessageStaticProps {
  children: string
  diagrams?: boolean
  variant?: 'chat' | 'document'
  className?: string
}

const parsedValueCache = new Map<string, Value>()

function parsedValue(md: string, grammarsReady: number): Value {
  const key = `${grammarsReady}:${md}`
  const cached = parsedValueCache.get(key)
  if (cached) return structuredClone(cached)
  const value = chatMarkdownToValue(md)
  parsedValueCache.set(key, value)
  return structuredClone(value)
}

export function MarkdownMessageStatic({
  children,
  diagrams = false,
  variant = 'document',
  className,
}: MarkdownMessageStaticProps) {
  const grammarsReady = useSyncExternalStore(onGrammarReady, () => readyLanguageIds().length)
  const [editor] = useState(() => createStaticEditor({ plugins: chatComposerPluginsStatic }))
  const value = useMemo(() => parsedValue(children, grammarsReady), [children, grammarsReady])
  const openFence = useMemo(
    () => (diagrams ? openDiagramFence(children, 0) : null),
    [diagrams, children],
  )
  const fence = useMemo(() => (diagrams ? { live: false, openFence } : null), [diagrams, openFence])

  return (
    <StreamingFenceContext.Provider value={fence}>
      <PlateStatic
        editor={editor}
        value={value}
        style={variant === 'chat' ? CHAT_PROSE_STYLE : undefined}
        className={cn('agent-prose', className)}
        data-selectable
      />
    </StreamingFenceContext.Provider>
  )
}
