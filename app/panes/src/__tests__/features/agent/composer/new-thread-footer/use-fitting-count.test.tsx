import { act, render, screen } from '@testing-library/react'
import { useLayoutEffect, useRef } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { observeResizes } from '@/__tests__/__fixtures__/transcript/transcript-layout'
import { useFittingCount } from '@/features/agent/composer/new-thread-footer/use-fitting-count'

function Row({ widths, onCount }: { widths: number[]; onCount?: (count?: number) => void }) {
  const row = useRef<HTMLDivElement>(null)
  const { fit: counted } = useFittingCount(
    row,
    widths.map((_, at) => String(at)),
  )
  useLayoutEffect(() => {
    onCount?.(counted)
  })
  return (
    <div ref={row} data-testid="row">
      {widths.map((width, at) => (
        <span key={at} data-footer-chip data-width={width} />
      ))}
      <span data-footer-more data-width={10} />
      <output>{counted}</output>
    </div>
  )
}

function sizeBy(available: number) {
  vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return Number(this.dataset.width ?? 0)
  })
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(available)
}

afterEach(() => vi.restoreAllMocks())

describe('useFittingCount', () => {
  it.each([
    ['all chips fit', 200, [40, 40, 40], 3],
    ['the ones that do not fit leave room for the more chip', 100, [40, 40, 40], 1],
    ['an empty row fits nothing', 100, [], 0],
  ])('%s', (_name, available, widths, expected) => {
    sizeBy(available)
    render(<Row widths={widths} />)
    expect(screen.getByRole('status').textContent).toBe(String(expected))
  })

  it('counts nothing for chips it has not measured yet', () => {
    const counts: (number | undefined)[] = []
    sizeBy(200)
    const view = render(<Row widths={[]} />)

    view.rerender(<Row widths={[40, 40]} onCount={(count) => counts.push(count)} />)

    expect(counts).toEqual([undefined, 2])
  })

  it('brings a chip back once it has narrowed enough to fit', () => {
    const observed = observeResizes()
    sizeBy(100)
    render(<Row widths={[40, 80]} />)
    expect(screen.getByRole('status').textContent).toBe('1')
    const wide = document.querySelectorAll<HTMLElement>('[data-footer-chip]')[1]!

    wide.dataset.width = '30'
    act(() => observed.get(wide)!([], {} as ResizeObserver))

    expect(screen.getByRole('status').textContent).toBe('2')
    vi.unstubAllGlobals()
  })
})
