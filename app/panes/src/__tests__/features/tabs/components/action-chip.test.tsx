import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { ActionChip, isActionChip } from '@/features/tabs/components/action-chip'
import type { SlotChip } from '@/sdk/slot/composer/slot-chip'

function chip(overrides: Partial<SlotChip>): SlotChip {
  return {
    extensionId: 'ext',
    segments: [
      { text: '+1', tone: 'positive', mono: false },
      { text: '-2', tone: 'negative', mono: false },
    ],
    ...overrides,
  }
}

function renderAction(source: SlotChip & { action: string }, onRun: (action: string) => void) {
  render(
    <TooltipProvider>
      <ActionChip chip={source} onRun={onRun} />
    </TooltipProvider>,
  )
}

describe('isActionChip', () => {
  it.each([
    { name: 'accepts a chip with an action', source: chip({ action: 'run' }), expected: true },
    { name: 'rejects a chip without one', source: chip({}), expected: false },
  ])('$name', ({ source, expected }) => {
    expect(isActionChip(source)).toBe(expected)
  })
})

describe('ActionChip', () => {
  it.each([
    {
      name: 'labels by tooltip',
      overrides: { tooltip: 'Review changes' },
      label: 'Review changes',
    },
    { name: 'labels by segment text without a tooltip', overrides: {}, label: '+1-2' },
  ])('$name', ({ overrides, label }) => {
    renderAction({ ...chip(overrides), action: 'run' }, vi.fn())
    expect(screen.getByRole('button', { name: label })).toBeTruthy()
  })

  it.each([
    { name: 'draws a known icon', icon: 'lock', svgs: 1 },
    { name: 'draws nothing for an unknown icon', icon: 'unknown', svgs: 0 },
  ])('$name', ({ icon, svgs }) => {
    renderAction({ ...chip({ icon }), action: 'run' }, vi.fn())
    expect(screen.getByRole('button').querySelectorAll('svg')).toHaveLength(svgs)
  })

  it('runs its action on click', async () => {
    const onRun = vi.fn()
    renderAction({ ...chip({}), action: 'git.openReview' }, onRun)
    await userEvent.click(screen.getByRole('button'))
    expect(onRun).toHaveBeenCalledWith('git.openReview')
  })
})
