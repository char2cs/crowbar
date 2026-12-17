import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { PathBreadcrumb } from '@/features/editor/components/toolbar/path-breadcrumb'

const SEGMENTS = ['src', 'lib', 'a.ts']

describe('PathBreadcrumb', () => {
  it('renders nothing without segments', () => {
    const { container } = render(<PathBreadcrumb segments={[]} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('shows every segment as plain text when it is not interactive', () => {
    render(<PathBreadcrumb segments={SEGMENTS} />)
    for (const segment of SEGMENTS) expect(screen.getByText(segment)).toBeInTheDocument()
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('shows segments as buttons when interactive and reports the clicked index and event', async () => {
    const onSegmentClick = vi.fn()
    render(<PathBreadcrumb segments={SEGMENTS} interactive onSegmentClick={onSegmentClick} />)
    expect(screen.getAllByRole('button')).toHaveLength(3)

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
})
