import type { DecoratedRange } from '@platejs/slate'
import type { NodeEntry, Path, Point, Value } from 'platejs'
import type { PlateEditor } from 'platejs/react'
import type { LeafDiff } from '@/features/agent/transcript/plate/fresh/leaf-diff'
import type { Node } from '@/features/agent/transcript/plate/message/node'
import {
  commonPrefixLength,
  commonSuffixLength,
  flattenText,
  lastLeaf,
  leafDivergences,
  markKeys,
  matchingLength,
  nodesEqual,
  ownPropsEqual,
  stableBlockCount,
  trailingTextDivergence,
} from '@/features/agent/transcript/plate/stream/streaming-value-blocks'
import type { TextDivergence } from '@/features/agent/transcript/plate/fresh/text-divergence'
import {
  splitIntoWords,
  staggerDelay,
} from '@/features/agent/transcript/plate/fresh/fresh-word-stagger'

export const CHAT_FRESH_MARK = 'chatFresh'
export const CHAT_FRESH_DELAY_MARK = 'chatFreshDelay'
export const CHAT_FRESH_BORN_MARK = 'chatFreshBornAt'
const CHAT_FRESH_HELD = 'chatFreshHeld'
export const CHAT_FRESH_WORD_INDEX_MARK = 'chatFreshWordIndex'
export const CHAT_FRESH_WORD_TOTAL_MARK = 'chatFreshWordTotal'

const SCROLL_LEAD_MS = 150

const WORD_SPLIT_CAP = 80

const CHARACTER = 'character'

interface FreshRun {
  generation: number
  path: Path
  start: number
  end: number
  wordOffset: number
  totalWords: number
  bornAt: number
}

const freshRuns = new WeakMap<PlateEditor, FreshRun[]>()
const settledGenerations = new WeakMap<PlateEditor, Set<number>>()
const freshGenerations = new WeakMap<PlateEditor, number>()

const MAX_LIVE_GENERATIONS = 60

function nextFreshGeneration(editor: PlateEditor): number {
  const next = (freshGenerations.get(editor) ?? 0) + 1
  freshGenerations.set(editor, next)
  return next
}

function pathEquals(a: Path, b: Path): boolean {
  return a.length === b.length && a.every((step, i) => step === b[i])
}

function recordRun(editor: PlateEditor, run: Omit<FreshRun, 'bornAt'>): void {
  const runs = freshRuns.get(editor) ?? []
  runs.push({
    ...run,
    bornAt: typeof performance === 'object' ? performance.now() : Date.now(),
  })
  freshRuns.set(editor, runs)
}

const pathKey = (path: Path) => path.join('.')

function pruneRuns(editor: PlateEditor, invalidFromBlock: number): void {
  const runs = freshRuns.get(editor)
  if (!runs?.length) return
  const settled = settledGenerations.get(editor)
  const floor = (freshGenerations.get(editor) ?? 0) - MAX_LIVE_GENERATIONS
  const live = (run: FreshRun) => !settled?.has(run.generation) && run.generation > floor
  const animating = new Set<string>()
  for (const run of runs) if (live(run)) animating.add(pathKey(run.path))
  const kept = runs.filter((run) => {
    if ((run.path[0] ?? 0) >= invalidFromBlock) return false
    if (live(run)) return true
    return animating.has(pathKey(run.path))
  })
  freshRuns.set(editor, kept)
  if (settled && kept.length === 0) settled.clear()
}

const pendingCleanup = new WeakMap<PlateEditor, number>()

function scheduleFadeCleanup(editor: PlateEditor): void {
  if (typeof requestAnimationFrame !== 'function') return
  if (pendingCleanup.has(editor)) return
  pendingCleanup.set(
    editor,
    requestAnimationFrame(() => {
      pendingCleanup.delete(editor)
      editor.api.redecorate?.()
    }),
  )
}

export function settleFreshGeneration(editor: PlateEditor, generation: number): void {
  const settled = settledGenerations.get(editor) ?? new Set<number>()
  if (settled.has(generation)) return
  settled.add(generation)
  settledGenerations.set(editor, settled)
  scheduleFadeCleanup(editor)
}

const settledWordCounts = new WeakMap<PlateEditor, Map<number, Set<number>>>()

export function settleFreshWord(
  editor: PlateEditor,
  generation: number,
  wordIndex: number,
  totalWords: number,
): void {
  const byGeneration = settledWordCounts.get(editor) ?? new Map<number, Set<number>>()
  const words = byGeneration.get(generation) ?? new Set<number>()
  words.add(wordIndex)
  byGeneration.set(generation, words)
  settledWordCounts.set(editor, byGeneration)
  if (words.size >= totalWords) settleFreshGeneration(editor, generation)
}

interface MarkSpan {
  path: Path
  start: number
  end: number
  delay: number
  wordIndex?: number
}

const asRange = (range: object) => range as unknown as DecoratedRange

const heldRange = ({ path, start, end }: MarkSpan): DecoratedRange =>
  asRange({
    anchor: { path, offset: start },
    focus: { path, offset: end },
    [CHAT_FRESH_HELD]: true,
  })

function freshRange(
  run: FreshRun,
  { path, start, end, delay, wordIndex }: MarkSpan,
): DecoratedRange {
  const wordMarks =
    wordIndex === undefined
      ? {}
      : { [CHAT_FRESH_WORD_INDEX_MARK]: wordIndex, [CHAT_FRESH_WORD_TOTAL_MARK]: run.totalWords }
  return asRange({
    anchor: { path, offset: start },
    focus: { path, offset: end },
    [CHAT_FRESH_MARK]: run.generation,
    [CHAT_FRESH_DELAY_MARK]: delay,
    [CHAT_FRESH_BORN_MARK]: run.bornAt,
    ...wordMarks,
  })
}

type RangeMaker = (span: MarkSpan) => DecoratedRange

function runRanges(run: FreshRun, path: Path, text: string, rangeOf: RangeMaker): DecoratedRange[] {
  if (run.totalWords > WORD_SPLIT_CAP) {
    return [rangeOf({ path, start: run.start, end: run.end, delay: SCROLL_LEAD_MS })]
  }
  let offset = run.start
  return splitIntoWords(text.slice(run.start, run.end)).map((word, i) => {
    const start = offset
    offset += word.length
    const wordIndex = run.wordOffset + i
    const delay = SCROLL_LEAD_MS + staggerDelay(wordIndex, run.totalWords)
    return rangeOf({ path, start, end: offset, delay, wordIndex })
  })
}

export function freshDecorations(editor: PlateEditor, [node, path]: NodeEntry): DecoratedRange[] {
  const text = (node as Node).text
  if (typeof text !== 'string') return []
  const runs = freshRuns.get(editor)
  if (!runs?.length) return []
  const settled = settledGenerations.get(editor)
  const floor = (freshGenerations.get(editor) ?? 0) - MAX_LIVE_GENERATIONS
  const isHeld = (run: FreshRun) => Boolean(settled?.has(run.generation)) || run.generation <= floor
  const rangeMaker = (run: FreshRun): RangeMaker =>
    isHeld(run) ? heldRange : (span) => freshRange(run, span)
  const paintable = (run: FreshRun) =>
    pathEquals(run.path, path) && run.end <= text.length && run.start < run.end
  return runs.flatMap((run) => (paintable(run) ? runRanges(run, path, text, rangeMaker(run)) : []))
}

const knownStablePrefix = new WeakMap<PlateEditor, number>()

function changedMarks(prev: Node, next: Node): Record<string, unknown> {
  const changed = markKeys(next).filter((k) => !(k in prev) || !nodesEqual(prev[k], next[k]))
  return Object.fromEntries(changed.map((k) => [k, next[k]]))
}

function replaceLeafText(editor: PlateEditor, path: Path, prevText: string, nextText: string) {
  if (prevText.length) {
    editor.tf.delete({ at: { path, offset: 0 }, distance: prevText.length, unit: CHARACTER })
  }
  if (!nextText.length) return
  editor.tf.insertText(nextText, { at: { path, offset: 0 } })
  recordRun(editor, {
    generation: nextFreshGeneration(editor),
    path,
    start: 0,
    end: nextText.length,
    wordOffset: 0,
    totalWords: splitIntoWords(nextText).length,
  })
}

function patchLeaf(editor: PlateEditor, { path, prev, next }: LeafDiff): void {
  const toUnset = markKeys(prev).filter((k) => !(k in next))
  if (toUnset.length) editor.tf.unsetNodes(toUnset, { at: path })
  const toSet = changedMarks(prev, next)
  if (Object.keys(toSet).length) editor.tf.setNodes(toSet, { at: path })
  const prevText = (prev.text as string) ?? ''
  const nextText = (next.text as string) ?? ''
  if (prevText !== nextText) replaceLeafText(editor, path, prevText, nextText)
}

function patchLeavesInPlace(editor: PlateEditor, diffs: LeafDiff[]): void {
  for (const diff of diffs) patchLeaf(editor, diff)
}

interface Skip {
  remaining: number
  take?: number
}

interface RunContext {
  editor: PlateEditor
  generation: number
  wordIndex: { current: number }
  total: number
  skip: Skip
}

function recordLeafRun(context: RunContext, text: string, path: Path): void {
  const { skip } = context
  const length = text.length
  if (length === 0) return
  if (skip.remaining >= length) {
    skip.remaining -= length
    return
  }
  const take = skip.take ?? Number.POSITIVE_INFINITY
  if (take <= 0) return
  const start = skip.remaining
  skip.remaining = 0
  const end = Math.min(length, start + take)
  if (skip.take !== undefined) skip.take -= end - start
  if (end <= start) return
  recordRun(context.editor, {
    generation: context.generation,
    path,
    start,
    end,
    wordOffset: context.wordIndex.current,
    totalWords: context.total,
  })
  context.wordIndex.current += splitIntoWords(text.slice(start, end)).length
}

function recordBlockRuns(context: RunContext, node: Node, path: Path): void {
  if (typeof node.text === 'string') {
    recordLeafRun(context, node.text, path)
    return
  }
  node.children?.forEach((child, i) => recordBlockRuns(context, child, [...path, i]))
}

interface ChildTails {
  prev: Node[]
  added: Node[]
}

function recordAddedRuns(editor: PlateEditor, tails: ChildTails, at: Path, kept: number): void {
  const prevText = tails.prev.map(flattenText).join('')
  const nextText = tails.added.map(flattenText).join('')
  const skip = { remaining: commonPrefixLength(prevText, nextText) }
  const context = {
    editor,
    generation: nextFreshGeneration(editor),
    wordIndex: { current: 0 },
    total: splitIntoWords(nextText.slice(skip.remaining)).length,
    skip,
  }
  tails.added.forEach((child, i) => recordBlockRuns(context, child, [...at, kept + i]))
}

function replaceChildTail(editor: PlateEditor, prevBlock: Node, nextBlock: Node, at: Path) {
  const prev = prevBlock.children
  const next = nextBlock.children
  if (!prev || !next) return false
  if (!ownPropsEqual(prevBlock, nextBlock)) return false
  const sharedLength = Math.min(prev.length, next.length)
  const kept = matchingLength(sharedLength, (i) => nodesEqual(prev[i], next[i]))
  if (kept === 0) return false
  for (let i = prev.length - 1; i >= kept; i--) editor.tf.removeNodes({ at: [...at, i] })
  const added = next.slice(kept)
  if (added.length === 0) return true
  editor.tf.insertNodes(added as Value, { at: [...at, kept] })
  recordAddedRuns(editor, { prev: prev.slice(kept), added }, at, kept)
  return true
}

function insertReplacement(editor: PlateEditor, insertAt: Point, replacement: string): void {
  editor.tf.insertText(replacement, { at: insertAt })
  recordRun(editor, {
    generation: nextFreshGeneration(editor),
    path: insertAt.path,
    start: insertAt.offset,
    end: insertAt.offset + replacement.length,
    wordOffset: 0,
    totalWords: splitIntoWords(replacement).length,
  })
}

function trimStale(editor: PlateEditor, endPoint: Point, staleLength: number, block: number) {
  if (staleLength <= 0) {
    pruneRuns(editor, Number.POSITIVE_INFINITY)
    return
  }
  pruneRuns(editor, block)
  editor.tf.delete({ at: endPoint, distance: staleLength, unit: CHARACTER, reverse: true })
}

function applyDivergence(
  editor: PlateEditor,
  prevBlock: Node,
  divergence: TextDivergence,
  block: number,
): boolean {
  const staleLength = (lastLeaf(prevBlock).text as string).length - divergence.keep
  if (staleLength === 0 && divergence.replacement === '') return true
  const endPoint = editor.api.end([block])
  if (!endPoint) return false
  trimStale(editor, endPoint, staleLength, block)
  if (divergence.replacement === '') return true
  const insertAt = staleLength > 0 ? editor.api.end([block]) : endPoint
  if (insertAt) insertReplacement(editor, insertAt, divergence.replacement)
  return true
}

function replaceWholeBlock(editor: PlateEditor, prevBlock: Node, nextBlock: Node, block: number) {
  editor.tf.removeNodes({ at: [block] })
  editor.tf.insertNodes([nextBlock] as Value, { at: [block] })
  const prevText = flattenText(prevBlock)
  const nextText = flattenText(nextBlock)
  const keepPrefix = commonPrefixLength(prevText, nextText)
  const keepSuffix = Math.min(commonSuffixLength(prevText, nextText), nextText.length - keepPrefix)
  const freshSuffix = nextText.slice(keepPrefix, nextText.length - keepSuffix)
  if (freshSuffix === '') return
  const context = {
    editor,
    generation: nextFreshGeneration(editor),
    wordIndex: { current: 0 },
    total: splitIntoWords(freshSuffix).length,
    skip: { remaining: keepPrefix, take: freshSuffix.length },
  }
  recordBlockRuns(context, nextBlock, [block])
}

function rewriteBlock(editor: PlateEditor, prevBlock: Node, nextBlock: Node, block: number) {
  const leafDiffs: LeafDiff[] = []
  const patchable =
    leafDivergences(prevBlock, nextBlock, [block], leafDiffs) && leafDiffs.length > 0
  pruneRuns(editor, block)
  if (patchable) {
    patchLeavesInPlace(editor, leafDiffs)
    return
  }
  if (replaceChildTail(editor, prevBlock, nextBlock, [block])) return
  replaceWholeBlock(editor, prevBlock, nextBlock, block)
}

function patchLastBlock(editor: PlateEditor, prevBlock: Node, nextBlock: Node, block: number) {
  const divergence = trailingTextDivergence(prevBlock, nextBlock)
  if (divergence) return applyDivergence(editor, prevBlock, divergence, block)
  rewriteBlock(editor, prevBlock, nextBlock, block)
  return true
}

function replaceBlocksFrom(editor: PlateEditor, prev: Value, next: Value, stable: number) {
  pruneRuns(editor, stable)
  const textFrom = (blocks: Value) =>
    blocks
      .slice(stable)
      .map((n) => flattenText(n as Node))
      .join('')
  const carriedOver = commonPrefixLength(textFrom(prev), textFrom(next))
  prev.slice(stable).forEach(() => editor.tf.removeNodes({ at: [stable] }))
  if (stable >= next.length) return
  const newNodes = next.slice(stable)
  const context = {
    editor,
    generation: nextFreshGeneration(editor),
    wordIndex: { current: 0 },
    total: splitIntoWords(textFrom(next).slice(carriedOver)).length,
    skip: { remaining: carriedOver },
  }
  editor.tf.insertNodes(newNodes as Value, { at: [stable] })
  newNodes.forEach((node, i) => recordBlockRuns(context, node as Node, [stable + i]))
}

function applyDiff(editor: PlateEditor, prev: Value, next: Value, stable: number) {
  const lastBlockChanged = stable === prev.length - 1 && stable === next.length - 1
  const handled =
    lastBlockChanged && patchLastBlock(editor, prev[stable] as Node, next[stable] as Node, stable)
  if (!handled) replaceBlocksFrom(editor, prev, next, stable)
}

export function applyStreamedValue(editor: PlateEditor, next: Value): void {
  const prev = editor.children as Value
  const startAt = Math.min(knownStablePrefix.get(editor) ?? 0, prev.length, next.length)
  const stable = startAt + stableBlockCount(prev.slice(startAt), next.slice(startAt))
  knownStablePrefix.set(editor, Math.min(stable, Math.max(next.length - 1, 0)))
  if (stable === prev.length && stable === next.length) return
  editor.tf.withoutNormalizing(() => applyDiff(editor, prev, next, stable))
}
