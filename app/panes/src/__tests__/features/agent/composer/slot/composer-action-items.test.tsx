import { describe, expect, it, vi } from 'vitest'
import { composerActionItems } from '@/features/agent/composer/slot/composer-action-items'
import type { SlotComposerAction } from '@/sdk/slot/composer/slot-composer-action'

const ACTION: SlotComposerAction = {
  extensionId: 'draw',
  id: 'draw.new',
  label: 'New sketch',
  icon: 'pencil',
  enabled: true,
}

describe('composerActionItems', () => {
  it.each([
    {
      name: 'an enabled action',
      action: ACTION,
      glyph: 'PencilSimple',
      checked: false,
      disabled: false,
    },
    {
      name: 'a checked action',
      action: { ...ACTION, checked: true },
      glyph: 'PencilSimple',
      checked: true,
      disabled: false,
    },
    {
      name: 'a disabled action',
      action: { ...ACTION, enabled: false },
      glyph: 'PencilSimple',
      checked: false,
      disabled: true,
    },
    {
      name: 'an action with an unknown icon',
      action: { ...ACTION, icon: 'nope' },
      glyph: 'PuzzlePiece',
      checked: false,
      disabled: false,
    },
  ])('states $name', ({ action, glyph, checked, disabled }) => {
    const [item] = composerActionItems([action], () => undefined)
    expect(item).toMatchObject({
      id: 'draw/draw.new',
      label: 'New sketch',
      glyph,
      checked,
      disabled,
    })
  })

  it('runs the action it was made from', () => {
    const run = vi.fn()
    composerActionItems([ACTION], run)[0]!.run()
    expect(run).toHaveBeenCalledWith(ACTION)
  })
})
