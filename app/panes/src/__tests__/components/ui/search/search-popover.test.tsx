import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { SearchPopover } from '@/components/ui/search/search-popover'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'

function renderSearch(props: Partial<React.ComponentProps<typeof SearchPopover>> = {}) {
  const handlers = { onChange: vi.fn(), onClose: vi.fn() }
  render(
    <TooltipProvider>
      <SearchPopover value="" placeholder="Find" {...handlers} {...props} />
    </TooltipProvider>,
  )
  return handlers
}

it('reports typed text', async () => {
  const { onChange } = renderSearch()
  await userEvent.type(screen.getByPlaceholderText('Find'), 'a')
  expect(onChange).toHaveBeenCalledWith('a')
})

it('offers to clear only when there is text', () => {
  renderSearch()
  expect(screen.queryByRole('button', { name: 'Clear search' })).toBeNull()
})

it('clears the text through the clear button', async () => {
  const { onChange } = renderSearch({ value: 'abc' })
  await userEvent.click(screen.getByRole('button', { name: 'Clear search' }))
  expect(onChange).toHaveBeenCalledWith('')
})

it('closes through the close button', async () => {
  const { onClose } = renderSearch()
  await userEvent.click(screen.getByRole('button', { name: 'Close search' }))
  expect(onClose).toHaveBeenCalledOnce()
})

it.each([
  ['Next match', 'onNext'],
  ['Previous match', 'onPrevious'],
] as const)('steps through matches with %s', async (label, handler) => {
  const step = vi.fn()
  renderSearch({ [handler]: step })
  await userEvent.click(screen.getByRole('button', { name: label }))
  expect(step).toHaveBeenCalledOnce()
})

it('disables match navigation when it cannot navigate', () => {
  renderSearch({ onNext: vi.fn(), onPrevious: vi.fn(), canNavigate: false })
  expect(screen.getByRole('button', { name: 'Next match' })).toBeDisabled()
  expect(screen.getByRole('button', { name: 'Previous match' })).toBeDisabled()
})

it('draws no match navigation without handlers', () => {
  renderSearch()
  expect(screen.queryByRole('button', { name: 'Next match' })).toBeNull()
})

it('shows the match label', () => {
  renderSearch({ matchLabel: '2 of 5' })
  expect(screen.getByText('2 of 5')).toBeInTheDocument()
})

it('toggles an option and shows it pressed', async () => {
  const onToggle = vi.fn()
  renderSearch({
    options: [{ id: 'case', label: 'Match case', icon: <span>Aa</span>, active: true, onToggle }],
  })
  const toggle = screen.getByRole('button', { name: 'Match case' })
  expect(toggle).toHaveAttribute('aria-pressed', 'true')
  await userEvent.click(toggle)
  expect(onToggle).toHaveBeenCalledOnce()
})

it('draws the extra slots it is given', () => {
  renderSearch({
    leadingControl: <span>lead</span>,
    extraActions: <span>extra</span>,
    secondaryRow: <span>second</span>,
  })
  expect(screen.getByText('lead')).toBeInTheDocument()
  expect(screen.getByText('extra')).toBeInTheDocument()
  expect(screen.getByText('second')).toBeInTheDocument()
})
