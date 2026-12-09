import { render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { HighlightWorkerPool } from '@/review/components/diff/highlight-worker-pool'

const workers = vi.hoisted(() => ({ create: vi.fn() }))

vi.mock('@pierre/diffs/worker/worker.js?worker', () => ({
  default: function HighlightWorker() {
    return workers.create()
  },
}))
vi.mock('@pierre/diffs/react', async () => {
  const { createElement } = await import('react')
  return {
    WorkerPoolContextProvider: (props: { children: ReactNode }) =>
      createElement('div', { 'data-testid': 'pool' }, props.children),
  }
})

afterEach(() => {
  vi.unstubAllGlobals()
  workers.create.mockReset()
})

describe('HighlightWorkerPool', () => {
  it('shares a pool of highlight workers when the browser can start one', () => {
    vi.stubGlobal('Worker', class {})
    workers.create.mockReturnValue({ terminate: vi.fn() })

    render(
      <HighlightWorkerPool>
        <span>diff</span>
      </HighlightWorkerPool>,
    )

    expect(screen.getByTestId('pool').textContent).toBe('diff')
  })

  it.each([
    { name: 'there are no workers', stub: undefined },
    { name: 'a worker cannot be started', stub: class {} },
  ])('highlights without a pool when $name', ({ stub }) => {
    vi.stubGlobal('Worker', stub)
    workers.create.mockImplementation(() => {
      throw new Error('blocked')
    })

    render(
      <HighlightWorkerPool>
        <span>diff</span>
      </HighlightWorkerPool>,
    )

    expect(screen.queryByTestId('pool')).toBeNull()
    expect(screen.getByText('diff')).toBeTruthy()
  })
})
