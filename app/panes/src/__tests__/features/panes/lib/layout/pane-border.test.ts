import type { CSSProperties } from 'react'
import { describe, expect, it, vi } from 'vitest'
import {
  buildInnerViewStyle,
  buildPaneAccentStyle,
  buildPaneContentStyle,
} from '@/features/panes/lib/layout/pane-border'
import type { PanePosition } from '@/features/panes/types/pane/pane-position'
vi.mock('@/lib/bridge/platform', () => ({ IS_MAC: true, IS_MOBILE: false, APPLE_KEYBOARD: true }))

const full: PanePosition = { atLeft: true, atTop: true, atRight: true, atBottom: true }
const notAtEdge: PanePosition = { atLeft: false, atTop: false, atRight: false, atBottom: false }
const left = { side: 'left', open: true } as const
const right = { side: 'right', open: true } as const

const INACTIVE = '1px solid var(--pane-border)'
const ACTIVE = 'var(--pane-accent-width) solid var(--pane-accent)'
const ROUND = 'var(--radius-lg)'

interface StyleCase {
  name: string
  position: PanePosition
  sidebar: { side: 'left' | 'right'; open: boolean }
  expected: CSSProperties
}

const contentCases: StyleCase[] = [
  {
    name: 'open right sidebar keeps the top-right corner rounded',
    position: full,
    sidebar: right,
    expected: { borderTopRightRadius: ROUND },
  },
  {
    name: 'collapsed right sidebar squares the corner it was covering',
    position: full,
    sidebar: { side: 'right', open: false },
    expected: { borderTopRightRadius: '0', borderRight: 'none' },
  },
  {
    name: 'collapsed left sidebar mirrors',
    position: full,
    sidebar: { side: 'left', open: false },
    expected: { borderTopLeftRadius: '0', borderLeft: 'none' },
  },
  {
    name: 'left sidebar, single pane: only TL rounded; right+bottom border hidden',
    position: full,
    sidebar: left,
    expected: {
      borderTopLeftRadius: ROUND,
      borderTopRightRadius: '0',
      borderBottomLeftRadius: '0',
      borderBottomRightRadius: '0',
      borderTop: INACTIVE,
      borderLeft: INACTIVE,
      borderRight: 'none',
      borderBottom: 'none',
    },
  },
  {
    name: 'left sidebar, H-split left pane: TL+TR rounded; bottom hidden',
    position: { ...full, atRight: false },
    sidebar: left,
    expected: {
      borderTopLeftRadius: ROUND,
      borderTopRightRadius: ROUND,
      borderBottomLeftRadius: '0',
      borderBottomRightRadius: '0',
      borderRight: INACTIVE,
      borderBottom: 'none',
    },
  },
  {
    name: 'left sidebar, H-split right pane: TL rounded only; right+bottom hidden',
    position: { ...full, atLeft: false },
    sidebar: left,
    expected: {
      borderTopLeftRadius: ROUND,
      borderTopRightRadius: '0',
      borderBottomLeftRadius: '0',
      borderRight: 'none',
    },
  },
  {
    name: 'left sidebar, V-split top pane: TL+BL rounded; right hidden',
    position: { ...full, atBottom: false },
    sidebar: left,
    expected: {
      borderTopLeftRadius: ROUND,
      borderTopRightRadius: '0',
      borderBottomLeftRadius: ROUND,
      borderBottomRightRadius: '0',
      borderBottom: INACTIVE,
    },
  },
  {
    name: 'left sidebar, V-split bottom pane: TL rounded; right+bottom hidden',
    position: { ...full, atTop: false },
    sidebar: left,
    expected: {
      borderTopLeftRadius: ROUND,
      borderTopRightRadius: '0',
      borderBottomLeftRadius: '0',
    },
  },
  {
    name: 'left sidebar, interior pane: all 4 corners rounded',
    position: notAtEdge,
    sidebar: left,
    expected: {
      borderTopLeftRadius: ROUND,
      borderTopRightRadius: ROUND,
      borderBottomLeftRadius: ROUND,
      borderBottomRightRadius: ROUND,
      borderLeft: INACTIVE,
      borderRight: INACTIVE,
      borderBottom: INACTIVE,
    },
  },
  {
    name: 'right sidebar, single pane: only TR rounded; left+bottom border hidden',
    position: full,
    sidebar: right,
    expected: {
      borderTopLeftRadius: '0',
      borderTopRightRadius: ROUND,
      borderBottomLeftRadius: '0',
      borderBottomRightRadius: '0',
      borderLeft: 'none',
      borderRight: INACTIVE,
      borderBottom: 'none',
    },
  },
  {
    name: 'right sidebar, H-split right pane (at sidebar): TL+TR rounded',
    position: { ...full, atLeft: false },
    sidebar: right,
    expected: { borderTopLeftRadius: ROUND, borderTopRightRadius: ROUND },
  },
  {
    name: 'gutter: single pane has the header-icon inset above and is flush elsewhere',
    position: full,
    sidebar: left,
    expected: { marginLeft: '0', marginTop: '7px', marginRight: '0', marginBottom: '0' },
  },
  {
    name: 'gutter: interior pane keeps 1px on every side',
    position: notAtEdge,
    sidebar: left,
    expected: { marginLeft: '1px', marginTop: '1px', marginRight: '1px', marginBottom: '1px' },
  },
  {
    name: 'gutter: V-split bottom pane keeps the plain 1px top gutter',
    position: { ...full, atTop: false },
    sidebar: left,
    expected: { marginTop: '1px' },
  },
  {
    name: 'gutter: collapsed sidebar side gives up its gutter',
    position: full,
    sidebar: { side: 'left', open: false },
    expected: { marginLeft: '0' },
  },
  {
    name: 'gutter: right sidebar is flush on both the chrome side and the left window edge',
    position: full,
    sidebar: right,
    expected: { marginRight: '0', marginLeft: '0' },
  },
]

describe('buildPaneContentStyle', () => {
  it.each(contentCases)('$name', ({ position, sidebar, expected }) => {
    expect(buildPaneContentStyle(position, sidebar)).toMatchObject(expected)
  })
})

describe('buildPaneAccentStyle', () => {
  it.each([
    {
      name: 'internal edges get the accent border, window edges stay none',
      position: full,
      expected: {
        borderTop: ACTIVE,
        borderLeft: ACTIVE,
        borderRight: 'none',
        borderBottom: 'none',
      },
    },
    {
      name: 'interior pane is accented on every side',
      position: notAtEdge,
      expected: {
        borderTop: ACTIVE,
        borderLeft: ACTIVE,
        borderRight: ACTIVE,
        borderBottom: ACTIVE,
      },
    },
  ])('$name', ({ position, expected }) => {
    expect(buildPaneAccentStyle(position, left)).toMatchObject(expected)
  })
})

describe('buildInnerViewStyle', () => {
  const edges = { left: 'borderLeft', right: 'borderRight', top: 'borderTop' } as const

  it.each(['left', 'right', 'top'] as const)('facing %s borders only that edge', (facing) => {
    const style = buildInnerViewStyle(facing)
    const bordered = Object.values(edges).filter((key) => style[key] === '1px solid var(--border)')
    expect(bordered).toEqual([edges[facing]])
    expect(style.borderBottom).toBe('none')
  })

  it.each(['left', 'right', 'top'] as const)('facing %s never rounds any corner', (facing) => {
    expect(buildInnerViewStyle(facing)).toMatchObject({
      borderTopLeftRadius: '0',
      borderTopRightRadius: '0',
      borderBottomLeftRadius: '0',
      borderBottomRightRadius: '0',
    })
  })
})
