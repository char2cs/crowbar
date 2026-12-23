import { useState } from 'react'
import type { PlateLeafProps } from 'platejs/react'
import { createPlatePlugin, PlateLeaf } from 'platejs/react'
import {
  CHAT_FRESH_BORN_MARK,
  CHAT_FRESH_MARK,
  CHAT_FRESH_WORD_INDEX_MARK,
  CHAT_FRESH_WORD_TOTAL_MARK,
  freshDecorations,
  settleFreshGeneration,
  settleFreshWord,
  createStreamState,
} from '@/features/agent/transcript/plate/stream/streaming-value-patch'
import { resumedFadeDelay } from '@/features/agent/transcript/plate/stream/streaming-fade-delay'

const isNumber = (value: unknown): value is number => typeof value === 'number'

interface FreshMarks {
  generation: unknown
  wordIndex: unknown
  totalWords: unknown
}

function settleFresh(editor: PlateLeafProps['editor'], marks: FreshMarks) {
  const { generation, wordIndex, totalWords } = marks
  if (!isNumber(generation)) return
  if (isNumber(wordIndex) && isNumber(totalWords)) {
    settleFreshWord(editor, generation, wordIndex, totalWords)
    return
  }
  settleFreshGeneration(editor, generation)
}

function useDelayOncePerRun({ editor, leaf }: PlateLeafProps, run: string): number {
  const [held, setHeld] = useState(() => ({ run, delay: resumedFadeDelay(editor, leaf) ?? 0 }))
  if (held.run === run) return held.delay
  const next = { run, delay: resumedFadeDelay(editor, leaf) ?? 0 }
  setHeld(next)
  return next.delay
}

function ChatFreshTextLeaf(props: PlateLeafProps) {
  const { editor, leaf, children } = props
  const record = leaf as unknown as Record<string, unknown>
  const marks = {
    generation: record[CHAT_FRESH_MARK],
    wordIndex: record[CHAT_FRESH_WORD_INDEX_MARK],
    totalWords: record[CHAT_FRESH_WORD_TOTAL_MARK],
  }
  const run = JSON.stringify([marks.generation, marks.wordIndex, record[CHAT_FRESH_BORN_MARK]])
  const delayMs = useDelayOncePerRun(props, run)
  return (
    <PlateLeaf {...props}>
      <span
        className="chat-fresh-text"
        style={{ animationDelay: `${delayMs}ms` }}
        onAnimationEnd={() => settleFresh(editor, marks)}
      >
        {children}
      </span>
    </PlateLeaf>
  )
}

export const ChatFreshTextPlugin = createPlatePlugin({
  key: CHAT_FRESH_MARK,
  node: { isLeaf: true },
  decorate: ({ editor, entry }) => freshDecorations(editor, entry),
})
  .extend(() => ({ options: { stream: createStreamState() } }))
  .withComponent(ChatFreshTextLeaf)
