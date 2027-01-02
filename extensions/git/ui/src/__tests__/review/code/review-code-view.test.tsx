import { render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { ReviewCodeView } from '@/review/code/review-code-view'
import { ScrollMemory } from '@/review/scroll/scroll-memory'

const surface = vi.hoisted(() => ({
  value: {} as Record<string, unknown>,
  viewer: { current: {} as Record<string, unknown> },
}))

vi.mock('@/review/surface/use-review-surface', () => ({
  useReviewSurface: () => surface.value,
}))
vi.mock('@/review/code/highlight-worker-pool', () => ({
  HighlightWorkerPool: (props: { children: ReactNode }) => props.children,
}))
vi.mock('@/review/code/diff-code-view', () => ({
  DiffCodeView: (props: Record<string, unknown>) => {
    surface.viewer.current = props
    return <div data-testid="viewer" />
  },
}))

function annotationHandlers() {
  return {
    onSelectedLinesChange: vi.fn(),
    renderAnnotation: vi.fn(),
    renderGutterUtility: vi.fn(),
  }
}

function wire(binaries: unknown[]) {
  surface.value = {
    binaries,
    annotations: annotationHandlers(),
    patchWindow: { handleRef: vi.fn(), scrolled: vi.fn() },
    options: { diffStyle: 'split' },
    header: { height: 44, rows: 1 },
    renderHeader: vi.fn(),
  }
}

function renderView() {
  render(<ReviewCodeView wsId="ws-1" files={[]} complete scrollMemory={new ScrollMemory()} />)
}

describe('ReviewCodeView', () => {
  it('gives the viewer the options and the file headers of the surface', () => {
    wire([])

    renderView()

    expect(screen.getByTestId('viewer')).toBeTruthy()
    expect(surface.viewer.current).toMatchObject({
      options: { diffStyle: 'split' },
      renderCustomHeader: surface.value.renderHeader,
    })
  })

  it('marks the scrolling element so the viewer can be found', () => {
    wire([])
    renderView()
    const scroller = document.createElement('div')

    const { containerRef } = surface.viewer.current as { containerRef(node: HTMLElement): void }
    containerRef(scroller)

    expect(scroller.hasAttribute('data-review-code-view-scroller')).toBe(true)
  })

  it.each([
    { binaries: [], shown: false },
    {
      binaries: [listed('logo.png', { isBinary: true })],
      shown: true,
    },
  ])('lists binary files above the viewer: $shown', ({ binaries, shown }) => {
    wire(binaries)

    renderView()

    expect(screen.queryByRole('region', { name: 'Binary files' }) !== null).toBe(shown)
  })
})
