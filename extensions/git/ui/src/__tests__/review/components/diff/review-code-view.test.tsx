import { render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { ReviewCodeView } from '@/review/components/diff/review-code-view'
import { ScrollMemory } from '@/review/components/diff/scroll-memory'

const surface = vi.hoisted(() => ({
  value: {} as Record<string, unknown>,
  viewer: { current: {} as Record<string, unknown> },
}))

vi.mock('@/review/components/diff/use-review-surface', () => ({
  useReviewSurface: () => surface.value,
}))
vi.mock('@/review/components/diff/highlight-worker-pool', () => ({
  HighlightWorkerPool: (props: { children: ReactNode }) => props.children,
}))
vi.mock('@/review/components/diff/diff-code-view', () => ({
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
    model: { binaries },
    annotations: annotationHandlers(),
    patchWindow: { handleRef: vi.fn(), runWindow: vi.fn() },
    items: [{ id: 'a.ts' }],
    options: { diffStyle: 'split' },
    signature: 'sig-1',
    markScroller: vi.fn(),
    renderHeaderMetadata: vi.fn(),
  }
}

function renderView() {
  render(<ReviewCodeView wsId="ws-1" files={[]} outline={[]} scrollMemory={new ScrollMemory()} />)
}

describe('ReviewCodeView', () => {
  it('gives the viewer the items and options of the surface and restarts it per set of files', () => {
    wire([])

    renderView()

    expect(screen.getByTestId('viewer')).toBeTruthy()
    expect(surface.viewer.current).toMatchObject({
      viewKey: 'sig-1',
      initialItems: [{ id: 'a.ts' }],
      options: { diffStyle: 'split' },
    })
  })

  it.each([
    { binaries: [], listed: false },
    {
      binaries: [{ path: 'logo.png', kind: 'binary', file: {} }],
      listed: true,
    },
  ])('lists binary files above the viewer: $listed', ({ binaries, listed }) => {
    wire(binaries)

    renderView()

    expect(screen.queryByRole('region', { name: 'Binary files' }) !== null).toBe(listed)
  })
})
