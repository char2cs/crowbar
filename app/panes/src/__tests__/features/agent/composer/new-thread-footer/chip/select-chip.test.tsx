import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { SelectChip } from '@/features/agent/composer/new-thread-footer/chip/select-chip'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import type { SlotChoice } from '@/sdk/slot/slot-choice'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotOptionsSource } from '@/sdk/slot/field/slot-options-source'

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
  over: {
    source?: SlotOptionsSource
    selection?: 'single' | 'multiple'
    value?: FieldValue
    claimOpen?: () => false | { typed: boolean }
    onDone?: (value: FieldValue) => void
  } = {},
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
      claimOpen={over.claimOpen}
      onDone={over.onDone ?? (() => {})}
    />,
  )
  return onChange
}
const many: SlotChoice[] = Array.from({ length: 8 }, (_, at) => ({
  value: `v${at}`,
  label: at === 1 ? 'Beta' : `Choice ${at}`,
  enabled: true,
}))
const trigger = () => screen.getByRole('button', { name: 'Branch' })
const open = () => userEvent.click(trigger())
const search = () => screen.queryByRole('textbox', { name: 'Search Branch' })
const listbox = () => screen.getByRole('listbox', { name: 'Options' })

beforeEach(() => {
  loads.loadChoices.mockReset()
  vi.spyOn(console, 'error').mockImplementation(() => {})
})

describe('SelectChip', () => {
  it('names its field until something is chosen, then names the choice', async () => {
    draw({ value: '' })
    expect(screen.getByRole('button', { name: 'Branch' }).textContent).toBe('Pick a branch')
  })

  it('shows the new labels when the footer updates its fixed choices', async () => {
    const chip = (value: SlotChoice[]) => (
      <SelectChip
        extensionId="git"
        field={field}
        source={{ kind: 'fixed', value }}
        selection="single"
        value="a"
        target={target}
        onChange={() => {}}
        onDone={() => {}}
      />
    )
    const { rerender } = render(chip(choices))
    rerender(chip([{ value: 'a', label: 'Renamed', enabled: true }]))

    expect(trigger().textContent).toBe('Renamed')
    await open()
    expect(screen.getAllByRole('option').map((o) => o.textContent)).toEqual(['Renamed'])
  })

  it('shows the label of the chosen option', () => {
    draw({ value: 'b' })
    expect(screen.getByRole('button', { name: 'Branch' }).textContent).toBe('Beta')
  })

  it('lists the choices, a disabled one disabled', async () => {
    draw()
    await open()
    expect(screen.getAllByRole('option').map((o) => o.textContent)).toEqual([
      'Alpha',
      'Beta',
      'Gamma',
    ])
    expect((screen.getByRole('option', { name: 'Gamma' }) as HTMLButtonElement).disabled).toBe(true)
    expect(loads.loadChoices).not.toHaveBeenCalled()
  })

  it('carries the same caret its neighbours do', () => {
    draw()
    expect(trigger().querySelector('svg')).toBeTruthy()
  })

  it('offers no search for a few fixed choices', async () => {
    draw()
    await open()
    expect(search()).toBeNull()
  })

  it('filters a long list locally as it is typed in', async () => {
    draw({ source: { kind: 'fixed', value: many } })
    await open()
    expect((search() as HTMLInputElement).placeholder).toBe('Search')
    await waitFor(() => expect(document.activeElement).toBe(search()))
    fireEvent.change(search()!, { target: { value: 'be' } })
    expect(screen.getAllByRole('option').map((o) => o.textContent)).toEqual(['Beta'])
    expect(loads.loadChoices).not.toHaveBeenCalled()
  })

  it('offers a search for a list an action answered, however short', async () => {
    loads.loadChoices.mockResolvedValue(choices)
    draw({ source: { kind: 'fromAction', value: 'git.remote-branches' } })
    await open()
    await waitFor(() => expect(search()).toBeTruthy())
    await waitFor(() => expect(document.activeElement).toBe(search()))
  })

  it('marks the chosen option with the picker’s tick', async () => {
    draw({ value: 'b' })
    await open()
    expect(screen.getByRole('option', { name: 'Beta' }).querySelector('svg')).toBeTruthy()
    expect(screen.getByRole('option', { name: 'Alpha' }).querySelector('svg')).toBeNull()
  })

  it.each([
    ['a few choices', choices, '{ArrowDown}{Enter}', 'b'],
    ['a disabled one passed over', choices, '{ArrowDown}{ArrowDown}{ArrowDown}{Enter}', 'b'],
    ['back up again', choices, '{ArrowDown}{ArrowUp}{Enter}', 'a'],
    ['a long list', many, '{ArrowDown}{ArrowDown}{Enter}', 'v2'],
  ])('moves by the arrows and picks by Enter: %s', async (_name, list, keys, expected) => {
    const onChange = draw({ source: { kind: 'fixed', value: list } })
    await open()
    await waitFor(() => expect(document.activeElement).toBe(search() ?? listbox()))
    await userEvent.keyboard(keys)
    expect(onChange).toHaveBeenCalledExactlyOnceWith(expected)
  })

  it('closes on Escape and hands on the value it still has', async () => {
    const onDone = vi.fn()
    draw({ value: 'a', onDone })
    await open()
    await waitFor(() => expect(document.activeElement).toBe(listbox()))
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(screen.queryByRole('listbox')).toBeNull())
    expect(onDone).toHaveBeenCalledExactlyOnceWith('a', 'dismissed')
  })

  it('closes after picking one of a single choice and hands on what was picked', async () => {
    const onDone = vi.fn()
    draw({ onDone })
    await open()
    await userEvent.click(screen.getByRole('option', { name: 'Beta' }))
    await waitFor(() => expect(screen.queryByRole('listbox')).toBeNull())
    expect(onDone).toHaveBeenCalledExactlyOnceWith('b', 'picked')
  })

  it('keeps the keyboard where it was handed when a pick beats the list’s own focus', async () => {
    render(<textarea aria-label="Message" />)
    const message = screen.getByRole('textbox', { name: 'Message' })
    draw({ onDone: () => message.focus() })
    fireEvent.click(trigger())
    fireEvent.click(screen.getByRole('option', { name: 'Beta' }))
    await act(() => new Promise((frame) => window.requestAnimationFrame(frame)))
    expect(document.activeElement).toBe(message)
  })

  it('leaves the keyboard with what is being typed when an asked list arrives late', async () => {
    let answer: (list: SlotChoice[]) => void = () => {}
    loads.loadChoices.mockReturnValue(new Promise<SlotChoice[]>((resolve) => (answer = resolve)))
    render(<textarea aria-label="Message" />)
    draw({
      source: { kind: 'fromAction', value: 'git.remote-branches' },
      claimOpen: () => ({ typed: false }),
    })
    const message = screen.getByRole('textbox', { name: 'Message' })
    message.focus()
    fireEvent(message, new InputEvent('beforeinput', { bubbles: true }))

    await act(async () => answer(choices))
    await act(() => new Promise((frame) => window.requestAnimationFrame(frame)))

    expect(listbox()).toBeTruthy()
    expect(document.activeElement).toBe(message)
  })

  it('brings the row the arrows reach into view', async () => {
    const reveal = vi.fn()
    HTMLElement.prototype.scrollIntoView = reveal
    draw({ source: { kind: 'fixed', value: many } })
    await open()
    await waitFor(() => expect(document.activeElement).toBe(search()))

    await userEvent.keyboard('{ArrowDown}')

    expect(reveal.mock.contexts.at(-1)).toBe(screen.getByRole('option', { name: 'Beta' }))
  })

  it('stays open while several are picked', async () => {
    draw({ selection: 'multiple', value: [] })
    await open()
    await userEvent.click(screen.getByRole('option', { name: 'Beta' }))
    expect(listbox()).toBeTruthy()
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

  it('names an asked list’s field while closed, its placeholder only while it loads', async () => {
    let answer: (list: SlotChoice[]) => void = () => {}
    loads.loadChoices.mockReturnValue(new Promise<SlotChoice[]>((resolve) => (answer = resolve)))
    draw({ source: { kind: 'fromAction', value: 'git.remote-branches' } })
    expect(trigger().textContent).toBe('Branch')

    await open()
    expect(screen.getByText('Pick a branch', { selector: 'p' })).toBeTruthy()
    await act(async () => answer(choices))

    expect(trigger().textContent).toBe('Branch')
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
