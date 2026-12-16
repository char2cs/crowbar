import { describe, expect, it } from 'vitest'
import {
  ALL_MODES,
  EDGE_BAND_HEAVY,
  NO_MODES,
  anyModeAllowed,
  dropModeAt,
  sameDrop,
  type AllowedModes,
  type DropMode,
} from '@/components/tree-dnd/drop-core'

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
  it('is true when the matrix left anything at all on the table', () => {
    expect(anyModeAllowed({ before: true, after: false, into: false })).toBe(true)
    expect(anyModeAllowed({ before: false, after: true, into: false })).toBe(true)
    expect(anyModeAllowed({ before: false, after: false, into: true })).toBe(true)
  })

  it('is false only for a total refusal', () => {
    expect(anyModeAllowed(NO_MODES)).toBe(false)
  })
})

describe('dropModeAt', () => {
  it('splits a row that cannot be nested into straight down the middle', () => {
    expect(dropModeAt(0.49, REORDER_MODES, EDGE_BAND_HEAVY)).toBe('before')
    expect(dropModeAt(0.5, REORDER_MODES, EDGE_BAND_HEAVY)).toBe('after')
  })

  it('gives the whole row to a nest when nesting is the only thing on offer', () => {
    expect(dropModeAt(0.01, modes({ before: false, after: false }), EDGE_BAND_HEAVY)).toBe('into')
    expect(dropModeAt(0.99, modes({ before: false, after: false }), EDGE_BAND_HEAVY)).toBe('into')
  })

  it('reorders in the outer band and nests in the middle', () => {
    expect(dropModeAt(0.1, ALL_MODES, EDGE_BAND_CONTAINER)).toBe('before')
    expect(dropModeAt(0.5, ALL_MODES, EDGE_BAND_CONTAINER)).toBe('into')
    expect(dropModeAt(0.9, ALL_MODES, EDGE_BAND_CONTAINER)).toBe('after')
  })

  it('takes the band as a number, so a wider one moves the boundaries with it', () => {
    expect(dropModeAt(0.25, ALL_MODES, EDGE_BAND_CONTAINER)).toBe('into')
    expect(dropModeAt(0.25, ALL_MODES, EDGE_BAND_HEAVY)).toBe('before')
    expect(dropModeAt(0.75, ALL_MODES, EDGE_BAND_HEAVY)).toBe('after')
  })

  it('treats the band edge itself as the nest, not the reorder', () => {
    expect(dropModeAt(EDGE_BAND_HEAVY, ALL_MODES, EDGE_BAND_HEAVY)).toBe('into')
    expect(dropModeAt(1 - EDGE_BAND_HEAVY, ALL_MODES, EDGE_BAND_HEAVY)).toBe('into')
  })

  it('returns null when the band lands on a mode the matrix refused', () => {
    expect(dropModeAt(0.9, modes({ after: false }), EDGE_BAND_HEAVY)).toBeNull()
    expect(dropModeAt(0.1, modes({ before: false }), EDGE_BAND_HEAVY)).toBeNull()
    expect(dropModeAt(0.1, modes({ into: false, before: false }), EDGE_BAND_HEAVY)).toBeNull()
    expect(dropModeAt(0.9, modes({ into: false, before: false }), EDGE_BAND_HEAVY)).toBe('after')
  })

  it('returns null for a total refusal, wherever the pointer is', () => {
    expect(dropModeAt(0.5, NO_MODES, EDGE_BAND_HEAVY)).toBeNull()
  })
})

describe('sameDrop', () => {
  const base = { kind: 'note', id: 'a', mode: 'before' as DropMode }

  it('is true only when the drop would draw and commit the same thing', () => {
    expect(sameDrop(base, { ...base })).toBe(true)
    expect(sameDrop(base, { ...base, id: 'b' })).toBe(false)
    expect(sameDrop(base, { ...base, kind: 'group' })).toBe(false)
    expect(sameDrop(base, { ...base, mode: 'after' })).toBe(false)
  })

  it('treats two nothings as the same nothing', () => {
    expect(sameDrop(null, null)).toBe(true)
    expect(sameDrop(base, null)).toBe(false)
    expect(sameDrop(null, base)).toBe(false)
  })
})
