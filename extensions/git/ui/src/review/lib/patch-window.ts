import type { WindowInput } from '../types/window-input'
import type { WindowPlan } from '../types/window-plan'

const LOOKAHEAD_FILES = 6

const EVICT_BEYOND_FILES = 20

const MAX_MATERIALIZED_FILES = 40

export const MAX_MATERIALIZED_LINES = 60_000

export const PATCH_LINE_CAP = 20_000

interface Candidate {
  path: string
  index: number
  distance: number
  held: boolean
}

interface Viewport {
  first: number
  last: number
}

interface Budget {
  files: number
  lines: number
}

interface HeldSplit {
  candidates: Candidate[]
  evict: string[]
}

export function planWindow(input: WindowInput): WindowPlan {
  const count = Math.min(input.total, input.paths.length)
  if (count <= 0) return { fetch: [], evict: [] }

  const indexOf = buildIndex(input.paths, count)
  const viewport = clampViewport(input.visible, count)
  const held = new Set(input.materialized)
  const split = splitHeld(held, indexOf, viewport, input.viewed)
  const candidates = [...split.candidates, ...incomingCandidates(input, held, viewport, count)]

  const dropped = shedOverBudget(candidates, input.lineCounts)
  const fetch = candidates.filter((c) => !c.held && !dropped.has(c))
  const shed = candidates.filter((c) => c.held && dropped.has(c)).map((c) => c.path)
  return {
    fetch: fetch.sort(byNearestFirst).map((c) => c.path),
    evict: sortEvictions([...split.evict, ...shed], indexOf, viewport),
  }
}

function buildIndex(paths: readonly string[], count: number): Map<string, number> {
  const firstSeenLast = paths.slice(0, count).map((path, i) => [path, i] as const)
  return new Map(firstSeenLast.reverse())
}

function clampViewport(visible: Viewport, count: number): Viewport {
  const first = clamp(visible.first, 0, count - 1)
  return { first, last: Math.max(first, clamp(visible.last, 0, count - 1)) }
}

function clamp(n: number, lo: number, hi: number): number {
  if (!Number.isFinite(n)) return lo
  return Math.min(hi, Math.max(lo, Math.trunc(n)))
}

function distanceFrom(index: number, viewport: Viewport): number {
  if (index < viewport.first) return viewport.first - index
  if (index > viewport.last) return index - viewport.last
  return 0
}

function heldCandidate(path: string, index: number, viewport: Viewport): Candidate {
  return { path, index, distance: distanceFrom(index, viewport), held: true }
}

function incomingCandidate(path: string, index: number, viewport: Viewport): Candidate {
  return { path, index, distance: distanceFrom(index, viewport), held: false }
}

function splitHeld(
  held: ReadonlySet<string>,
  indexOf: ReadonlyMap<string, number>,
  viewport: Viewport,
  viewed: ReadonlySet<string> | undefined,
): HeldSplit {
  const unindexed = [...held].filter((path) => !indexOf.has(path))
  const indexed = [...held].flatMap((path) => {
    const index = indexOf.get(path)
    return index === undefined ? [] : [heldCandidate(path, index, viewport)]
  })
  const unwanted = (c: Candidate) => viewed?.has(c.path) === true || c.distance > EVICT_BEYOND_FILES
  return {
    candidates: indexed.filter((c) => !unwanted(c)),
    evict: [...unindexed, ...indexed.filter(unwanted).map((c) => c.path)],
  }
}

function incomingCandidates(
  input: WindowInput,
  held: ReadonlySet<string>,
  viewport: Viewport,
  count: number,
): Candidate[] {
  const from = Math.max(0, viewport.first - LOOKAHEAD_FILES)
  const to = Math.min(count - 1, viewport.last + LOOKAHEAD_FILES)
  return input.paths
    .slice(from, to + 1)
    .map((path, offset) => incomingCandidate(path, from + offset, viewport))
    .filter((c) => !held.has(c.path) && !input.viewed?.has(c.path))
}

function shedOverBudget(
  candidates: readonly Candidate[],
  lineCounts: Readonly<Record<string, number>>,
): ReadonlySet<Candidate> {
  const furthest = [...candidates].sort(byFurthestFirst).filter((c) => c.distance > 0)
  const total = {
    files: candidates.length,
    lines: candidates.reduce((sum, c) => sum + linesOf(c, lineCounts), 0),
  }
  return new Set(furthest.slice(0, countToShed(furthest, total, lineCounts)))
}

function countToShed(
  furthest: readonly Candidate[],
  total: Budget,
  lineCounts: Readonly<Record<string, number>>,
): number {
  let files = total.files
  let lines = total.lines
  for (const [shed, c] of furthest.entries()) {
    if (files <= MAX_MATERIALIZED_FILES && lines <= MAX_MATERIALIZED_LINES) return shed
    files--
    lines -= linesOf(c, lineCounts)
  }
  return furthest.length
}

function linesOf(c: Candidate, lineCounts: Readonly<Record<string, number>>): number {
  return Math.min(lineCounts[c.path] ?? 0, PATCH_LINE_CAP)
}

function byNearestFirst(a: Candidate, b: Candidate): number {
  return a.distance - b.distance || a.index - b.index
}

function byFurthestFirst(a: Candidate, b: Candidate): number {
  return b.distance - a.distance || a.index - b.index
}

function sortEvictions(
  paths: readonly string[],
  indexOf: ReadonlyMap<string, number>,
  viewport: Viewport,
): string[] {
  const distanceOf = (path: string) => {
    const index = indexOf.get(path)
    return index === undefined ? Infinity : distanceFrom(index, viewport)
  }
  return [...paths].sort((a, b) => {
    const [da, db] = [distanceOf(a), distanceOf(b)]
    if (da !== db) return db - da
    return (indexOf.get(a) ?? 0) - (indexOf.get(b) ?? 0)
  })
}
