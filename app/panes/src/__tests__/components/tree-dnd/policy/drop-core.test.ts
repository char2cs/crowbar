import { describe, expect, it } from 'vitest'
import {
  ALL_MODES,
  EDGE_BAND_HEAVY,
  NO_MODES,
  anyModeAllowed,
  dropModeAt,
  sameDrop,
} from '@/components/tree-dnd/policy/drop-core'
import type { AllowedModes } from '@/components/tree-dnd/policy/allowed-modes'
import type { DropMode } from '@/components/tree-dnd/policy/drop-mode'

const REORDER_MODES: AllowedModes = { before: true, after: true, into: false }
const EDGE_BAND_CONTAINER = 0.2

const modes = (over: Partial<AllowedModes> = {}): AllowedModes => ({ ...ALL_MODES, ...over })

describe('the answers a matrix gives', () => {
  it('spells each refusal and permission exactly once', () => {
    expect(NO_MODES).toEqual({ before: false, after: false, into: false })
    expect(ALL_MODES).toEqual({ before: true, after: true, into: true })
  })

  it('offers the heavy band at a third of the row', () => {
    expect(EDGE_BAND_HEAVY).toBe(0.3)
  })
})

describe('anyModeAllowed', () => {
  it.each([
    ['only before', { before: true, after: false, into: false }, true],
    ['only after', { before: false, after: true, into: false }, true],
    ['only into', { before: false, after: false, into: true }, true],
    ['a total refusal', NO_MODES, false],
  ])('%s: the matrix left anything on the table is %s', (_name, allowed, any) => {
    expect(anyModeAllowed(allowed)).toBe(any)
  })
})

describe('dropModeAt', () => {
  const nestOnly = modes({ before: false, after: false })
  it.each([
    [
      'splits a non-nestable row down the middle, before',
      0.49,
      REORDER_MODES,
      EDGE_BAND_HEAVY,
      'before',
    ],
    [
      'splits a non-nestable row down the middle, after',
      0.5,
      REORDER_MODES,
      EDGE_BAND_HEAVY,
      'after',
    ],
    ['gives the whole row to a lone nest, top', 0.01, nestOnly, EDGE_BAND_HEAVY, 'into'],
    ['gives the whole row to a lone nest, bottom', 0.99, nestOnly, EDGE_BAND_HEAVY, 'into'],
    ['reorders in the outer band, top', 0.1, ALL_MODES, EDGE_BAND_CONTAINER, 'before'],
    ['nests in the middle', 0.5, ALL_MODES, EDGE_BAND_CONTAINER, 'into'],
    ['reorders in the outer band, bottom', 0.9, ALL_MODES, EDGE_BAND_CONTAINER, 'after'],
    ['takes the band as a number: narrow band nests', 0.25, ALL_MODES, EDGE_BAND_CONTAINER, 'into'],
    [
      'takes the band as a number: wide band reorders, top',
      0.25,
      ALL_MODES,
      EDGE_BAND_HEAVY,
      'before',
    ],
    [
      'takes the band as a number: wide band reorders, bottom',
      0.75,
      ALL_MODES,
      EDGE_BAND_HEAVY,
      'after',
    ],
    ['treats the top band edge as the nest', EDGE_BAND_HEAVY, ALL_MODES, EDGE_BAND_HEAVY, 'into'],
    [
      'treats the bottom band edge as the nest',
      1 - EDGE_BAND_HEAVY,
      ALL_MODES,
      EDGE_BAND_HEAVY,
      'into',
    ],
    [
      'refuses a band that lands on a refused after',
      0.9,
      modes({ after: false }),
      EDGE_BAND_HEAVY,
      null,
    ],
    [
      'refuses a band that lands on a refused before',
      0.1,
      modes({ before: false }),
      EDGE_BAND_HEAVY,
      null,
    ],
    [
      'refuses a split row landing on a refused before',
      0.1,
      modes({ into: false, before: false }),
      EDGE_BAND_HEAVY,
      null,
    ],
    [
      'keeps an allowed after on a split row',
      0.9,
      modes({ into: false, before: false }),
      EDGE_BAND_HEAVY,
      'after',
    ],
    ['refuses everything under a total refusal', 0.5, NO_MODES, EDGE_BAND_HEAVY, null],
  ])('%s', (_name, ratio, allowed, band, mode) => {
    expect(dropModeAt(ratio, allowed, band)).toBe(mode)
  })
})

describe('sameDrop', () => {
  const base = { kind: 'note', id: 'a', mode: 'before' as DropMode }

  it.each([
    ['an identical drop', base, { ...base }, true],
    ['another id', base, { ...base, id: 'b' }, false],
    ['another kind', base, { ...base, kind: 'group' }, false],
    ['another mode', base, { ...base, mode: 'after' as DropMode }, false],
    ['two nothings', null, null, true],
    ['a drop and nothing', base, null, false],
    ['nothing and a drop', null, base, false],
  ])('%s', (_name, a, b, same) => {
    expect(sameDrop(a, b)).toBe(same)
  })
})
