import { render } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { enterSheetShell, leaveSheetShell } from '@/__tests__/__fixtures__/shell/sheet-shell'
import { PlacesSheet } from '@/features/agent/composer/new-thread-footer/chip/places-sheet'
import type { SlotChoice } from '@/sdk/slot/slot-choice'

const DEV: SlotChoice = { value: 'dev', label: 'dev', enabled: true }
const CHOICES: SlotChoice[] = [
  { value: 'main', label: 'main', icon: 'lock', enabled: true },
  DEV,
  { value: 'gone', label: 'gone', enabled: false },
]

function open(selection: 'single' | 'multiple', chosen: string[]) {
  const shell = enterSheetShell('places')
  const actions = { onPick: vi.fn(), onLeave: vi.fn() }
  const held = { chosen, selection }
  render(<PlacesSheet title="Branch" choices={CHOICES} {...held} {...actions} />)
  return { shell, ...actions }
}

afterEach(leaveSheetShell)

describe('PlacesSheet', () => {
  it.each([
    { selection: 'single', chosen: 'dev', icon: undefined },
    { selection: 'multiple', chosen: undefined, icon: { kind: 'symbol', name: 'Check' } },
  ] as const)('marks what a $selection choice holds', ({ selection, chosen, icon }) => {
    const wish = open(selection, ['dev']).shell.wishOf('places')

    expect(wish.places).toEqual([
      { id: 'main', title: 'main', icon: { kind: 'symbol', name: 'Lock' } },
      { id: 'dev', title: 'dev', icon },
    ])
    expect(wish.chosen).toBe(chosen)
  })

  it.each([
    ['dev', [[DEV]]],
    ['gone', []],
  ])('takes %s only when it can be picked', async (place, picks) => {
    const { shell, onPick } = open('single', [])

    await shell.answer({ kind: 'pickPlace', place })

    expect(onPick.mock.calls).toEqual(picks)
  })

  it('says that it was left', async () => {
    const { shell, onLeave } = open('single', [])
    await shell.answer({ kind: 'closed' })
    expect(onLeave).toHaveBeenCalledOnce()
  })
})
