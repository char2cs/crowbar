import { afterEach, describe, expect, it, vi } from 'vitest'
import { followShellSheets } from '@/entries/shell/follow-shell-sheets'
import { leaveSheetShell } from '@/__tests__/__fixtures__/shell/sheet-shell'
import { askShell, shellDraws } from '@/lib/shell/sheet/shell-sheets'
import type { PaneClient } from '@/sdk/pane/pane-client'
import type { ShellPart } from '@/sdk/around/shell-part'
import type { Wish } from '@/sdk/wish/wish'

const WISH: Wish = { kind: 'places', title: 'Where', places: [] }

function shellWith(parts: ShellPart[]) {
  const wish = vi.fn<PaneClient['wish']>((_wish, onAnswer) => {
    onAnswer({ kind: 'pickPlace', place: 'main' })
    return { change: () => undefined, close: () => undefined }
  })
  followShellSheets({ wish, onShellDraws: (listener) => (listener(parts), () => undefined) })
  return wish
}

afterEach(leaveSheetShell)

describe('followShellSheets', () => {
  it.each<{ parts: ShellPart[]; drawn: boolean }>([
    { parts: [], drawn: false },
    { parts: ['places'], drawn: true },
  ])('knows from $parts whether the shell draws the places', ({ parts, drawn }) => {
    shellWith(parts)
    expect(shellDraws('places')).toBe(drawn)
  })

  it('sends a wish of the page to the shell and brings the answer back', async () => {
    const wish = shellWith(['places'])

    await expect(askShell(WISH)).resolves.toEqual({ kind: 'pickPlace', place: 'main' })

    expect(wish).toHaveBeenCalledExactlyOnceWith(WISH, expect.any(Function))
  })
})
