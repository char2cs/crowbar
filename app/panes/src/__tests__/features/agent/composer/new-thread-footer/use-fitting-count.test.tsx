import { render } from '@testing-library/react'
import { useRef } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { useFittingCount } from '@/features/agent/composer/new-thread-footer/use-fitting-count'

function Row({ widths, onFit }: { widths: number[]; onFit: (fit: number) => void }) {
  const row = useRef<HTMLDivElement>(null)
  onFit(useFittingCount(row, widths.length))
  return (
    <div ref={row} data-testid="row">
      {widths.map((width, at) => (
        <span key={at} data-footer-chip data-width={width} />
      ))}
      <span data-footer-more data-width={10} />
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
    const seen: number[] = []
    render(<Row widths={widths} onFit={(fit) => seen.push(fit)} />)
    expect(seen.at(-1)).toBe(expected)
  })
})
