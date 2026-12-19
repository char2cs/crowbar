import { render, screen } from '@testing-library/react'
import { useRef } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { useFittingCount } from '@/features/agent/composer/new-thread-footer/fit/use-fitting-count'

function Row({ widths }: { widths: number[] }) {
  const row = useRef<HTMLDivElement>(null)
  const fit = useFittingCount(row, widths.length)
  return (
    <div ref={row} data-testid="row">
      {widths.map((width, at) => (
        <span key={at} data-footer-chip data-width={width} />
      ))}
      <span data-footer-more data-width={10} />
      <output>{fit}</output>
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
})
