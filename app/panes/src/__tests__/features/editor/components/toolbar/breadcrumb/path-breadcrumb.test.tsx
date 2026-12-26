import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { PathBreadcrumb } from '@/features/editor/components/toolbar/breadcrumb/path-breadcrumb'

const SEGMENTS = ['src', 'lib', 'a.ts']

describe('PathBreadcrumb', () => {
  it('renders nothing without segments', () => {
    const { container } = render(<PathBreadcrumb segments={[]} />)
    expect(container).toBeEmptyDOMElement()
  })

  it.each([
    ['not interactive', false, 0],
    ['interactive', true, 3],
  ])('shows every segment, as a button only when %s', (_, interactive, buttons) => {
    render(<PathBreadcrumb segments={SEGMENTS} interactive={interactive} />)
    for (const segment of SEGMENTS) expect(screen.getByText(segment)).toBeInTheDocument()
    expect(screen.queryAllByRole('button')).toHaveLength(buttons)
  })

  it('reports the clicked segment index and event', async () => {
    const onSegmentClick = vi.fn()
    render(<PathBreadcrumb segments={SEGMENTS} interactive onSegmentClick={onSegmentClick} />)

    await userEvent.click(screen.getByRole('button', { name: 'lib' }))

    expect(onSegmentClick).toHaveBeenCalledOnce()
    expect(onSegmentClick.mock.calls[0]?.[0]).toBe(1)
    expect(onSegmentClick.mock.calls[0]?.[1]).toHaveProperty('type', 'click')
  })

  it('hands each segment button to setSegmentRef and clears it on unmount', () => {
    const setSegmentRef = vi.fn()
    const { unmount } = render(
      <PathBreadcrumb segments={SEGMENTS} interactive setSegmentRef={setSegmentRef} />,
    )
    expect(
      setSegmentRef.mock.calls.filter(([, el]) => el instanceof HTMLButtonElement),
    ).toHaveLength(3)
    unmount()
    expect(setSegmentRef.mock.calls.filter(([, el]) => el === null)).toHaveLength(3)
  })

  it.each([
    ['static', false],
    ['interactive', true],
  ])('keeps the file name out of the part of a %s path that scrolls away', (_, interactive) => {
    render(<PathBreadcrumb segments={SEGMENTS} interactive={interactive} />)
    const directories = screen.getByRole('group', { name: 'Folders' })
    expect(directories).toContainElement(screen.getByText('src'))
    expect(directories).toContainElement(screen.getByText('lib'))
    expect(directories).not.toContainElement(screen.getByText('a.ts'))
  })
})
