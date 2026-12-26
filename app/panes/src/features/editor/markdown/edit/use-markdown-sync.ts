import { useCallback, useEffect, useReducer, useRef, useState } from 'react'
import type { Value } from 'platejs'
import { usePlateEditor } from 'platejs/react'
import { joinFrontmatter, splitFrontmatter } from '../source/markdown-frontmatter'
import { markdownPlugins } from '../rule/markdown-plugins'
import type { MarkdownSource } from '../source/markdown-source'
import { parseMarkdown, plateValueToMarkdown } from '../source/markdown-serialization'
import type { RichMarkdownDocument } from '../source/rich-markdown-document'

const SINK_DELAY_MS = 150
const SELECTION_OPERATION = 'set_selection'

type PlateEditor = NonNullable<ReturnType<typeof usePlateEditor>>
type SyncInput = Pick<
  RichMarkdownDocument,
  'content' | 'revision' | 'write' | 'holdPending' | 'followExternal'
>

interface InitialMarkdown {
  frontmatter: string
  initialValue: Value
  source: MarkdownSource
}

interface SyncState {
  frontmatter: string
  source: MarkdownSource
  baseline: string
  synced: string | null
  revision: number
  timer: ReturnType<typeof setTimeout> | null
}

function parseInitial(content: string | null): InitialMarkdown {
  const { frontmatter, body } = splitFrontmatter(content ?? '')
  const { value, source } = parseMarkdown(body)
  return { frontmatter, initialValue: value, source }
}

function serialize(editor: PlateEditor, frontmatter: string, source: MarkdownSource): string {
  return joinFrontmatter(frontmatter, plateValueToMarkdown(editor.children as Value, source))
}

function isSelectionOnly(editor: PlateEditor): boolean {
  const ops = editor.operations
  return ops.length > 0 && ops.every((op) => op.type === SELECTION_OPERATION)
}

const replaceFrontmatter = (_current: string, next: string) => next

function cancelSink(state: SyncState): void {
  if (state.timer) clearTimeout(state.timer)
  state.timer = null
}

function useSyncState(
  editor: PlateEditor,
  initial: InitialMarkdown,
  { content, revision = 0 }: SyncInput,
): SyncState {
  const ref = useRef<SyncState | null>(null)
  if (ref.current === null) {
    const { frontmatter, source } = initial
    const baseline = serialize(editor, frontmatter, source)
    ref.current = { frontmatter, source, baseline, synced: content, revision, timer: null }
  }
  return ref.current
}

function useFlush(editor: PlateEditor, state: SyncState, write: SyncInput['write']) {
  return useCallback(() => {
    cancelSink(state)
    if (!write) return
    const markdown = serialize(editor, state.frontmatter, state.source)
    if (markdown === state.baseline) return
    write(markdown, state.revision)
    state.baseline = markdown
    state.synced = markdown
  }, [write, editor, state])
}

function useSink(editor: PlateEditor, state: SyncState, flush: () => void) {
  return useCallback(() => {
    if (isSelectionOnly(editor)) return
    cancelSink(state)
    state.timer = setTimeout(flush, SINK_DELAY_MS)
  }, [editor, state, flush])
}

function useAdopt(
  editor: PlateEditor,
  state: SyncState,
  showFrontmatter: (frontmatter: string) => void,
) {
  return useCallback(
    (text: string, revision = state.revision) => {
      const holdsEdits = serialize(editor, state.frontmatter, state.source) !== state.baseline
      if (text !== state.synced && holdsEdits) return
      state.revision = revision
      if (text === state.synced) return
      state.synced = text
      const { frontmatter, body } = splitFrontmatter(text)
      const parsed = parseMarkdown(body)
      state.frontmatter = frontmatter
      state.source = parsed.source
      showFrontmatter(frontmatter)
      editor.tf.setValue(parsed.value)
      state.baseline = serialize(editor, frontmatter, parsed.source)
    },
    [editor, state, showFrontmatter],
  )
}

function stopAndFlush(stop: () => void, flush: () => void) {
  return () => {
    stop()
    flush()
  }
}

export function useMarkdownSync(input: SyncInput) {
  const { content, revision, write, holdPending, followExternal } = input
  const [initial] = useState(() => parseInitial(content))
  const [frontmatterText, showFrontmatter] = useReducer(replaceFrontmatter, initial.frontmatter)
  const editor = usePlateEditor({ plugins: markdownPlugins, value: initial.initialValue })
  const state = useSyncState(editor, initial, input)
  const flush = useFlush(editor, state, write)
  const onChange = useSink(editor, state, flush)
  const adopt = useAdopt(editor, state, showFrontmatter)

  useEffect(() => followExternal?.(adopt), [followExternal, adopt])
  useEffect(() => {
    if (content !== null) adopt(content, revision)
  }, [content, revision, adopt])
  useEffect(() => stopAndFlush(holdPending(flush), flush), [holdPending, flush])

  return { editor, frontmatterText, onChange }
}
