import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/composer/new-thread-footer/select-chip.test.tsx
import { SelectChip } from '@/features/agent/composer/new-thread-footer/chip/select-chip'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import type { SlotChoice } from '@/sdk/slot/composer/slot-choice'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotOptionsSource } from '@/sdk/slot/field/slot-options-source'
=======
import { SelectChip } from '@/features/agent/composer/new-thread-footer/chip/select-chip'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import type { SlotChoice } from '@/sdk/slot/composer/slot-choice'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotOptionsSource } from '@/sdk/slot/field/slot-options-source'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/composer/new-thread-footer/chip/select-chip.test.tsx

const loads = vi.hoisted(() => ({ loadChoices: vi.fn() }))
vi.mock('@/features/agent/composer/new-thread-footer/feed/load-choices', () => loads)

const choices: SlotChoice[] = [
  { value: 'a', label: 'Alpha', enabled: true },
  { value: 'b', label: 'Beta', enabled: true },
  { value: 'c', label: 'Gamma', enabled: false },
]
const field: SlotField = {
  id: 'branch',
  label: 'Branch',
  kind: { kind: 'text' },
  required: false,
  placeholder: 'Pick a branch',
}
const target = { spaceId: 's1', folderId: 'f1' }

function draw(
  over: { source?: SlotOptionsSource; selection?: 'single' | 'multiple'; value?: FieldValue } = {},
) {
  const onChange = vi.fn()
  render(
    <SelectChip
      extensionId="git"
      field={field}
      source={over.source ?? { kind: 'fixed', value: choices }}
      selection={over.selection ?? 'single'}
      value={over.value ?? ''}
      target={target}
      onChange={onChange}
    />,
  )
  return onChange
}
const open = () => userEvent.click(screen.getByRole('button', { name: 'Branch' }))

beforeEach(() => {
  loads.loadChoices.mockReset()
  vi.spyOn(console, 'error').mockImplementation(() => {})
})

describe('SelectChip', () => {
  it('names its field until something is chosen, then names the choice', async () => {
    draw({ value: '' })
    expect(screen.getByRole('button', { name: 'Branch' }).textContent).toBe('Pick a branch')
  })

  it('shows the label of the chosen option', () => {
    draw({ value: 'b' })
    expect(screen.getByRole('button', { name: 'Branch' }).textContent).toBe('Beta')
  })

  it('filters the options locally as it is typed in and lists disabled ones disabled', async () => {
    draw()
    await open()
    expect(screen.getAllByRole('option').map((o) => o.textContent)).toEqual([
      'Alpha',
      'Beta',
      'Gamma',
    ])
    expect((screen.getByRole('option', { name: 'Gamma' }) as HTMLButtonElement).disabled).toBe(true)
    fireEvent.change(screen.getByRole('textbox', { name: 'Search Branch' }), {
      target: { value: 'be' },
    })
    expect(screen.getAllByRole('option').map((o) => o.textContent)).toEqual(['Beta'])
    expect(loads.loadChoices).not.toHaveBeenCalled()
  })

  it.each([
    ['one choice', 'single', '', 'Beta', 'b'],
    ['a second choice added', 'multiple', ['a'], 'Beta', ['a', 'b']],
    ['a chosen one removed', 'multiple', ['a', 'b'], 'Alpha', ['b']],
  ] as const)('picks %s', async (_name, selection, value, label, expected) => {
    const onChange = draw({ selection, value: value as FieldValue })
    await open()
    await userEvent.click(screen.getByRole('option', { name: label }))
    expect(onChange).toHaveBeenCalledExactlyOnceWith(expected)
  })

  it('asks the action once per opening, showing the placeholder until it answers', async () => {
    let answer: (list: SlotChoice[]) => void = () => {}
    loads.loadChoices.mockReturnValue(new Promise<SlotChoice[]>((resolve) => (answer = resolve)))
    draw({ source: { kind: 'fromAction', value: 'git.remote-branches' } })
    await open()
    expect(screen.getByText('Pick a branch', { selector: 'p' })).toBeTruthy()
    expect(loads.loadChoices).toHaveBeenCalledExactlyOnceWith({
      extensionId: 'git',
      action: 'git.remote-branches',
      ...target,
    })
    answer(choices)
    await waitFor(() => expect(screen.getAllByRole('option')).toHaveLength(3))
    expect(loads.loadChoices).toHaveBeenCalledOnce()
  })

  it('says so when the action cannot be asked', async () => {
    loads.loadChoices.mockRejectedValue(new Error('down'))
    draw({ source: { kind: 'fromAction', value: 'git.remote-branches' } })
    await open()
    expect(await screen.findByText('Could not load options')).toBeTruthy()
  })
})
