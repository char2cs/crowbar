import { useContext, useMemo, useState, useSyncExternalStore } from 'react'
import { ParsedMessagesContext } from '@/features/agent/transcript/plate/parsed-messages'
import { createStaticEditor, PlateStatic } from 'platejs/static'

import { lastResult } from '@/features/agent/lib/last-result'
import { chatComposerPluginsStatic } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
import { chatMarkdownToReading } from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { CHAT_PROSE_STYLE } from '@/features/agent/transcript/plate/message/chat-prose-style'
import { StreamingFenceContext } from '@/features/agent/transcript/plate/stream/streaming-fence'
import { openDiagramFence } from '@/features/agent/transcript/plate/stream/streaming-markdown-parse'
import { onGrammarReady, readyLanguageIds } from '@/features/editor/lib/grammar/shiki-grammars'
import { cn } from '@/lib/styling/class-names'

interface MarkdownMessageStaticProps {
  children: string
  diagrams?: boolean
  variant?: 'chat' | 'document'
  className?: string
}

interface Source {
  md: string
  grammarsReady: number
}

function parsedValueMemo() {
  return lastResult(
    ({ md, grammarsReady }: Source) => `${grammarsReady}:${md}`,
    ({ md }) => chatMarkdownToReading(md),
  )
}

export function MarkdownMessageStatic({
  children,
  diagrams = false,
  variant = 'document',
  className,
}: MarkdownMessageStaticProps) {
  const grammarsReady = useSyncExternalStore(onGrammarReady, () => readyLanguageIds().length)
  const [editor] = useState(() => createStaticEditor({ plugins: chatComposerPluginsStatic }))
  const [parsedValue] = useState(parsedValueMemo)
  const transcript = useContext(ParsedMessagesContext)
  const value = useMemo(
    () =>
      transcript
        ? transcript.read(children, grammarsReady)
        : parsedValue({ md: children, grammarsReady }),
    [transcript, parsedValue, children, grammarsReady],
  )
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
