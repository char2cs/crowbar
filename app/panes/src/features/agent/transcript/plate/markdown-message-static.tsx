import { useMemo, useSyncExternalStore } from 'react'
import type { Value } from 'platejs'
import { createStaticEditor, PlateStatic } from 'platejs/static'

import { chatComposerPluginsStatic } from '@/features/agent/composer/plate/chat-composer-plugins'
import { chatMarkdownToValue } from '@/features/agent/composer/plate/chat-composer-serialization'
import { CHAT_PROSE_STYLE } from '@/features/agent/transcript/plate/chat-prose-style'
import { StreamingFenceContext } from '@/features/agent/transcript/plate/streaming-fence'
import { openDiagramFence } from '@/features/agent/transcript/plate/streaming-markdown-parse'
import { onGrammarReady, readyLanguageIds } from '@/features/editor/lib/shiki-grammars'
import { cn } from '@/lib/utils'

interface MarkdownMessageStaticProps {
  children: string
  diagrams?: boolean
  variant?: 'chat' | 'document'
  className?: string
}

interface ParsedEntry {
  value: Value
  grammarsReady: number
}

const parsedValueCache = new Map<string, ParsedEntry>()

function parsedValue(md: string, grammarsReady: number): Value {
  const cached = parsedValueCache.get(md)
  if (!cached) {
    const value = chatMarkdownToValue(md)
    parsedValueCache.set(md, { value, grammarsReady })
    return value
  }
  if (cached.grammarsReady !== grammarsReady) {
    cached.value = structuredClone(cached.value)
    cached.grammarsReady = grammarsReady
  }
  return cached.value
}

let staticEditor: ReturnType<typeof createStaticEditor> | null = null
function sharedStaticEditor() {
  return (staticEditor ??= createStaticEditor({ plugins: chatComposerPluginsStatic }))
}

export function MarkdownMessageStatic({
  children,
  diagrams = false,
  variant = 'document',
  className,
}: MarkdownMessageStaticProps) {
  const grammarsReady = useSyncExternalStore(onGrammarReady, () => readyLanguageIds().length)
  const value = useMemo(() => parsedValue(children, grammarsReady), [children, grammarsReady])
  const openFence = useMemo(
    () => (diagrams ? openDiagramFence(children, 0) : null),
    [diagrams, children],
  )
  const fence = useMemo(() => (diagrams ? { live: false, openFence } : null), [diagrams, openFence])

  return (
    <StreamingFenceContext.Provider value={fence}>
      <PlateStatic
        editor={sharedStaticEditor()}
        value={value}
        style={variant === 'chat' ? CHAT_PROSE_STYLE : undefined}
        className={cn('agent-prose', className)}
        data-selectable
      />
    </StreamingFenceContext.Provider>
  )
}
