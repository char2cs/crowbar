import { render, cleanup } from '@testing-library/react'
import { describe, it, expect, afterEach, vi } from 'vitest'
import { Toolbar } from '@/components/ui/toolbar/toolbar'
import { ToolbarButton } from '@/components/ui/toolbar/toolbar-button'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

function renderToolbar(ui: React.ReactNode) {
  const errors = vi.spyOn(console, 'error').mockImplementation(() => {})
  const { container } = render(
    <TooltipProvider>
      <Toolbar>{ui}</Toolbar>
    </TooltipProvider>,
  )
  return { container, errors }
}

function nestingComplaints(calls: unknown[][]): unknown[][] {
  return calls.filter((call) =>
    call.some((arg) => typeof arg === 'string' && /cannot (be a descendant of|contain)/.test(arg)),
  )
}

describe('ToolbarButton + tooltip', () => {
  it.each([
    ['a toggle button', { tooltip: 'Bold (⌘+B)', pressed: false }],
    ['a plain button', { tooltip: 'Link (⌘+K)' }],
  ])('renders %s with no nested <button> and no DOM-nesting warning', (_name, props) => {
    const { container, errors } = renderToolbar(
      <ToolbarButton {...props}>
        <span>icon</span>
      </ToolbarButton>,
    )

    expect(container.querySelector('button button')).toBeNull()
    expect(container.querySelectorAll('button')).toHaveLength(1)
    expect(nestingComplaints(errors.mock.calls)).toEqual([])
  })

  it.each([
    [true, 'true'],
    [false, 'false'],
  ])('exposes pressed=%s as aria-pressed once the trigger is wired to it', (pressed, expected) => {
    const { container } = renderToolbar(
      <ToolbarButton tooltip="Bold (⌘+B)" pressed={pressed}>
        <span>B</span>
      </ToolbarButton>,
    )

    expect(container.querySelector('button')?.getAttribute('aria-pressed')).toBe(expected)
  })
})
